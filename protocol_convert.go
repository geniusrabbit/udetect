package udetect

import (
	"net"
	"strings"

	"github.com/demdxx/langlib"
	"github.com/geniusrabbit/gogeo"
	"github.com/google/uuid"

	"github.com/geniusrabbit/udetect/protocol"
)

// This file maps the Go detector types onto the wire protocol and back.
// The client ([Client.Detect]) and the server adapter (udetect/server) both
// use it, so a field added here travels in both directions.

// RequestToProto converts a detection request to the wire format.
func RequestToProto(req *Request) (*protocol.Request, error) {
	if req == nil {
		return &protocol.Request{}, nil
	}
	uid, err := protocol.UUIDFrom(req.UID)
	if err != nil {
		return nil, err
	}
	sessid, err := protocol.UUIDFrom(req.SessID)
	if err != nil {
		return nil, err
	}
	return &protocol.Request{
		Udid:            req.UDID,
		Uid:             uid,
		Sessid:          sessid,
		Ip:              req.IP,
		Ua:              req.UA,
		Url:             req.URL,
		Ref:             req.Ref,
		DNT:             req.DNT == 1,
		LMT:             req.LMT == 1,
		Adblock:         req.AdBlock == 1,
		PrivateBrowsing: req.PrivateBrowsing == 1,
		Js:              req.JS == 1,
		Languages:       LanguagesISO2(req.Languages),
		PrimaryLanguage: LanguageISO2(req.PrimaryLanguage),
		FlashVer:        req.FlashVer,
		Width:           int32(req.Width),
		Height:          int32(req.Height),
		ClientHints:     clientHintsToProto(req.ClientHints),
	}, nil
}

// RequestFromProto converts a wire request to the detector request.
// Extensions are not part of the protocol.
func RequestFromProto(p *protocol.Request) *Request {
	if p == nil {
		return &Request{}
	}
	req := &Request{
		UDID:            p.GetUdid(),
		UID:             uuidOf(p.GetUid()),
		SessID:          uuidOf(p.GetSessid()),
		IP:              p.GetIp(),
		UA:              p.GetUa(),
		URL:             p.GetUrl(),
		Ref:             p.GetRef(),
		DNT:             b2i8(p.GetDNT()),
		LMT:             b2i8(p.GetLMT()),
		AdBlock:         b2i8(p.GetAdblock()),
		PrivateBrowsing: b2i8(p.GetPrivateBrowsing()),
		JS:              b2i8(p.GetJs()),
		PrimaryLanguage: langlib.CodeFromString(p.GetPrimaryLanguage()),
		FlashVer:        p.GetFlashVer(),
		Width:           int(p.GetWidth()),
		Height:          int(p.GetHeight()),
		ClientHints:     clientHintsFromProto(p.GetClientHints()),
	}
	for _, l := range p.GetLanguages() {
		if code := langlib.CodeFromString(l); !code.IsUndefined() {
			req.Languages = append(req.Languages, code)
		}
	}
	return req
}

// ResponseToProto converts a detection result to the wire format.
func ResponseToProto(resp *Response) (*protocol.Response, error) {
	out := &protocol.Response{}
	if resp == nil {
		return out, nil
	}
	if u := resp.User; u != nil {
		uid, err := protocol.UUIDFrom(u.UUID)
		if err != nil {
			return nil, err
		}
		out.User = &protocol.User{
			Uuid:        uid,
			Fingerprint: u.FingerPrintID,
			AgeStart:    int32(u.AgeStart),
			AgeEnd:      int32(u.AgeEnd),
		}
		if sid, err := uuid.Parse(u.SessionID); err == nil {
			if out.User.Sessid, err = protocol.UUIDFrom(sid); err != nil {
				return nil, err
			}
		}
		if u.Keywords != "" {
			out.User.Keywords = strings.Split(u.Keywords, ",")
		}
	}
	if d := resp.Device; d != nil {
		out.Device = &protocol.Device{
			Id:             uint64(d.ID),
			SeriesId:       uint64(d.SeriesID),
			Make:           d.Make,
			Model:          d.Model,
			Connectiontype: protocol.ConnType(d.ConnType),
			Devicetype:     protocol.DeviceType(d.DeviceType),
			Height:         int32(d.Height),
			Width:          int32(d.Width),
			Ppi:            int32(d.PPI),
			PxRatio:        float32(d.PxRatio),
			Hwver:          d.HwVer,
		}
		if os := d.OS; os != nil {
			out.Device.Os = &protocol.OS{Id: uint64(os.ID), VersionId: uint64(os.VersionID), Name: os.Name, Version: os.Version}
		}
		if b := d.Browser; b != nil {
			out.Device.Browser = &protocol.Browser{
				Id:        b.ID,
				VersionId: b.VersionID,
				Name:      b.Name,
				Version:   b.Version,
				IsRobot:   int32(b.IsRobot),
				IsWebview: int32(b.IsWebView),
			}
		}
	}
	if g := resp.Geo; g != nil {
		out.Geo = &protocol.GeoLocation{
			Lat:           float32(g.Lat),
			Lon:           float32(g.Lon),
			Country:       g.Country.ISO2(),
			RegionFIPS104: g.RegionFIPS104,
			Metro:         g.Metro,
			City:          g.City,
			Zip:           g.ZIP,
			UtcOffset:     int32(g.UTCOffset),
		}
		if len(g.IP) > 0 {
			out.Geo.Ip = g.IP.String()
		}
		if g.Region != 0 {
			out.Geo.Region = g.Region.String()
		}
		if c := g.Carrier; c != nil {
			out.Geo.Carrier = &protocol.Carrier{Id: uint64(c.ID), Name: c.Name, Code: c.Code}
		}
	}
	return out, nil
}

// ResponseFromProto converts a wire response to the detection result. The
// browser fields that only the request knows (DNT, UA, languages, ...) are
// taken from req, as the protocol does not echo them.
func ResponseFromProto(p *protocol.Response, req *Request) *Response {
	if req == nil {
		req = &Request{}
	}
	pu, pd, pg := p.GetUser(), p.GetDevice(), p.GetGeo()
	user := &User{
		UUID:          uuidOf(pu.GetUuid()),
		FingerPrintID: pu.GetFingerprint(),
		AgeStart:      int(pu.GetAgeStart()),
		AgeEnd:        int(pu.GetAgeEnd()),
		Keywords:      strings.Join(pu.GetKeywords(), ","),
	}
	if user.UUID == uuid.Nil {
		user.UUID = req.UID
	}
	if user.UUID == uuid.Nil {
		user.UUID = uuid.New()
	}
	if sid := uuidOf(pu.GetSessid()); sid != uuid.Nil {
		user.SessionID = sid.String()
	} else if req.SessID != uuid.Nil {
		user.SessionID = req.SessID.String()
	}
	pos, pbr := pd.GetOs(), pd.GetBrowser()
	return &Response{
		User: user,
		Device: &Device{
			ID:       uint(pd.GetId()),
			SeriesID: uint(pd.GetSeriesId()),
			Make:     pd.GetMake(),
			Model:    pd.GetModel(),
			OS: &OS{
				ID:        uint(pos.GetId()),
				VersionID: uint(pos.GetVersionId()),
				Name:      pos.GetName(),
				Version:   pos.GetVersion(),
			},
			Browser: &Browser{
				ID:              pbr.GetId(),
				VersionID:       pbr.GetVersionId(),
				Name:            pbr.GetName(),
				Version:         pbr.GetVersion(),
				DNT:             req.DNT,
				LMT:             req.LMT,
				AdBlock:         req.AdBlock,
				PrivateBrowsing: req.PrivateBrowsing,
				UA:              req.UA,
				Ref:             req.Ref,
				JS:              req.JS,
				Languages:       req.Languages,
				PrimaryLanguage: req.PrimaryLanguage,
				FlashVer:        req.FlashVer,
				Width:           req.Width,
				Height:          req.Height,
				IsRobot:         int8(pbr.GetIsRobot()),
				IsWebView:       int8(pbr.GetIsWebview()),
				Extensions:      req.Extensions,
			},
			IFA:        req.UDID,
			ConnType:   int(pd.GetConnectiontype()),
			DeviceType: DeviceType(pd.GetDevicetype()),
			Height:     int(pd.GetHeight()),
			Width:      int(pd.GetWidth()),
			PPI:        int(pd.GetPpi()),
			PxRatio:    float64(pd.GetPxRatio()),
			HwVer:      pd.GetHwver(),
		},
		Geo: &Geo{
			IP:            net.ParseIP(pg.GetIp()),
			Lat:           float64(pg.GetLat()),
			Lon:           float64(pg.GetLon()),
			Country:       gogeo.CountryCode2ByString(pg.GetCountry()),
			Region:        gogeo.RegionCodeByString(pg.GetRegion()),
			RegionFIPS104: pg.GetRegionFIPS104(),
			Metro:         pg.GetMetro(),
			City:          pg.GetCity(),
			ZIP:           pg.GetZip(),
			UTCOffset:     PrepareUTCOffset(int(pg.GetUtcOffset())),
			Carrier: &Carrier{
				ID:   uint(pg.GetCarrier().GetId()),
				Name: pg.GetCarrier().GetName(),
				Code: pg.GetCarrier().GetCode(),
			},
		},
	}
}

func clientHintsToProto(ch *ClientHints) *protocol.ClientHints {
	if ch.IsEmpty() {
		return nil
	}
	out := &protocol.ClientHints{
		Platform:        ch.Platform,
		PlatformVersion: ch.PlatformVersion,
		Mobile:          ch.Mobile,
		Model:           ch.Model,
		Make:            ch.Make,
		Arch:            ch.Architecture,
		Bitness:         ch.Bitness,
	}
	for _, b := range ch.Brands {
		out.Brands = append(out.Brands, &protocol.BrandVersion{Brand: b.Brand, Version: b.Version})
	}
	return out
}

func clientHintsFromProto(p *protocol.ClientHints) *ClientHints {
	if p == nil {
		return nil
	}
	ch := &ClientHints{
		Platform:        p.GetPlatform(),
		PlatformVersion: p.GetPlatformVersion(),
		Model:           p.GetModel(),
		Make:            p.GetMake(),
		Architecture:    p.GetArch(),
		Bitness:         p.GetBitness(),
	}
	if p.Mobile != nil {
		mobile := p.GetMobile()
		ch.Mobile = &mobile
	}
	for _, b := range p.GetBrands() {
		ch.Brands = append(ch.Brands, BrandVersion{Brand: b.GetBrand(), Version: b.GetVersion()})
	}
	if ch.IsEmpty() {
		return nil
	}
	return ch
}

func uuidOf(p *protocol.UUID) uuid.UUID {
	if p == nil || len(p.GetValue()) == 0 {
		return uuid.Nil
	}
	id, err := p.UUIDObject()
	if err != nil {
		return uuid.Nil
	}
	return id
}

func b2i8(b bool) int8 {
	if b {
		return 1
	}
	return 0
}
