// Package server exposes any detector as the udetect Detector service
// (gRPC, and HTTP through grpc-gateway with
// protocol.RegisterDetectorHandlerServer).
//
// It is the counterpart of udetect.Client: both convert with
// udetect.RequestToProto / RequestFromProto and ResponseToProto /
// ResponseFromProto, so client hints, catalog version IDs, the device
// series and the WebView flag cross the wire unchanged. A remote detector
// built on it gives the same result as running the detector in process.
package server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/geniusrabbit/udetect"
	"github.com/geniusrabbit/udetect/protocol"
)

// Detector is what the server runs for every request, e.g.
// adcorelib personification/simple.SimpleClient.
type Detector interface {
	Detect(ctx context.Context, req *udetect.Request) (*udetect.Response, error)
}

// Server implements protocol.DetectorServer on a Detector.
type Server struct {
	protocol.UnimplementedDetectorServer
	detector Detector
}

var _ protocol.DetectorServer = (*Server)(nil)

// New returns a Detector service for d.
func New(d Detector) *Server {
	return &Server{detector: d}
}

// Detect implements protocol.DetectorServer.
func (s *Server) Detect(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	if s.detector == nil {
		return nil, status.Error(codes.Unavailable, "udetect: no detector")
	}
	resp, err := s.detector.Detect(ctx, udetect.RequestFromProto(req))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out, err := udetect.ResponseToProto(resp)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return out, nil
}
