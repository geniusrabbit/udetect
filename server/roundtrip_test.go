package server

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/demdxx/langlib"
	"github.com/geniusrabbit/gogeo"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/geniusrabbit/udetect"
	"github.com/geniusrabbit/udetect/protocol"
)

// recordingDetector returns resp and remembers the request it got.
type recordingDetector struct {
	got  *udetect.Request
	resp *udetect.Response
	err  error
}

func (d *recordingDetector) Detect(_ context.Context, req *udetect.Request) (*udetect.Response, error) {
	d.got = req
	return d.resp, d.err
}

// grpcTransport adapts the generated client to udetect.Transport.
type grpcTransport struct {
	conn   *grpc.ClientConn
	client protocol.DetectorClient
}

func (t *grpcTransport) Detect(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	return t.client.Detect(ctx, req)
}

func (t *grpcTransport) Close() error { return t.conn.Close() }

// remoteClient serves d over an in-memory gRPC connection and returns a
// udetect.Client talking to it.
func remoteClient(t *testing.T, d Detector) *udetect.Client {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	protocol.RegisterDetectorServer(srv, New(d))
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	client := udetect.NewClient(&grpcTransport{conn: conn, client: protocol.NewDetectorClient(conn)})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestRemoteRoundTripKeepsEveryField(t *testing.T) {
	mobile := false
	req := &udetect.Request{
		UDID:            "ifa-1",
		UID:             uuid.MustParse("6f1b1b3a-0d4e-4c7a-9b52-0a6b2a9f0001"),
		SessID:          uuid.MustParse("6f1b1b3a-0d4e-4c7a-9b52-0a6b2a9f0002"),
		IP:              "203.0.113.7",
		UA:              "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0",
		URL:             "https://pub.example/page",
		Ref:             "https://pub.example/",
		DNT:             1,
		JS:              1,
		Languages:       []langlib.Code{langlib.CodeFromString("de")},
		PrimaryLanguage: langlib.CodeFromString("en"),
		Width:           1920,
		Height:          1080,
		ClientHints: &udetect.ClientHints{
			Brands:          []udetect.BrandVersion{{Brand: "Microsoft Edge", Version: "131.0.2903.70"}},
			Platform:        "Windows",
			PlatformVersion: "15.0.0",
			Mobile:          &mobile,
			Model:           "",
			Make:            "Microsoft",
			Architecture:    "x86",
			Bitness:         "64",
		},
	}
	detected := &udetect.Response{
		User: &udetect.User{
			UUID:          req.UID,
			SessionID:     req.SessID.String(),
			FingerPrintID: "fp",
			AgeStart:      25,
			AgeEnd:        34,
			Keywords:      "news,sport",
		},
		Device: &udetect.Device{
			ID:         15,
			SeriesID:   7,
			Make:       "Microsoft",
			Model:      "Surface",
			DeviceType: udetect.DeviceTypePC,
			ConnType:   2,
			Width:      1920,
			Height:     1080,
			PPI:        96,
			PxRatio:    1.5,
			HwVer:      "9",
			OS:         &udetect.OS{ID: 10, VersionID: 1011, Name: "Windows", Version: "11.0"},
			Browser:    &udetect.Browser{ID: 7, VersionID: 731, Name: "Edge", Version: "131.0.2903.70", IsRobot: 0, IsWebView: 1},
		},
		Geo: &udetect.Geo{
			IP:      net.ParseIP("203.0.113.7"),
			Country: gogeo.CountryCode2ByString("DE"),
			City:    "Berlin",
			ZIP:     "10115",
			Lat:     52.5,
			Lon:     13.25,
			Carrier: &udetect.Carrier{ID: 3, Name: "Telekom", Code: "26201"},
		},
	}
	det := &recordingDetector{resp: detected}
	resp, err := remoteClient(t, det).Detect(context.Background(), req)
	require.NoError(t, err)

	// The server-side detector sees the request as the client sent it
	require.Equal(t, req.ClientHints, det.got.ClientHints)
	require.Equal(t, req.UA, det.got.UA)
	require.Equal(t, req.UID, det.got.UID)
	require.Equal(t, req.SessID, det.got.SessID)
	require.Equal(t, req.Languages, det.got.Languages)
	require.Equal(t, req.PrimaryLanguage, det.got.PrimaryLanguage)
	require.Equal(t, int8(1), det.got.DNT)
	require.Equal(t, 1920, det.got.Width)

	// The client gets back what the detector returned
	require.Equal(t, detected.User.UUID, resp.User.UUID)
	require.Equal(t, detected.User.SessionID, resp.User.SessionID)
	require.Equal(t, "news,sport", resp.User.Keywords)
	d := resp.Device
	require.Equal(t, uint(15), d.ID)
	require.Equal(t, uint(7), d.SeriesID)
	require.Equal(t, udetect.DeviceTypePC, d.DeviceType)
	require.Equal(t, "Surface", d.Model)
	require.Equal(t, *detected.Device.OS, *d.OS)
	require.Equal(t, uint64(731), d.Browser.VersionID)
	require.Equal(t, int8(1), d.Browser.IsWebView)
	require.Equal(t, "Edge", d.Browser.Name)
	require.Equal(t, req.UA, d.Browser.UA, "request-only browser fields come from the request")
	require.Equal(t, "DE", resp.Geo.Country.ISO2())
	require.Equal(t, "Berlin", resp.Geo.City)
	require.Equal(t, "Telekom", resp.Geo.Carrier.Name)
	require.True(t, resp.Geo.IP.Equal(net.ParseIP("203.0.113.7")))
}

func TestRemoteRoundTripMinimal(t *testing.T) {
	// A detector answering with nothing: no panic on nil sub-messages, a
	// generated user id, empty device parts
	det := &recordingDetector{resp: &udetect.Response{}}
	resp, err := remoteClient(t, det).Detect(context.Background(), &udetect.Request{UA: "x"})
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, resp.User.UUID)
	require.NotNil(t, resp.Device.OS)
	require.NotNil(t, resp.Device.Browser)
	require.Nil(t, det.got.ClientHints)
}

func TestRemoteDetectorError(t *testing.T) {
	det := &recordingDetector{err: errors.New("catalog not loaded")}
	_, err := remoteClient(t, det).Detect(context.Background(), &udetect.Request{UA: "x"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "catalog not loaded")
}
