package api

import (
	"context"
	"math/rand"
	"strings"

	"github.com/geniusrabbit/gogeo"

	"github.com/geniusrabbit/udetect"
)

// Detector is a demo detector. It works on the udetect Go types; the
// service is built with server.New(&Detector{}), which converts the wire
// protocol both ways. A real service would run e.g. adcorelib
// personification/simple.SimpleClient here.
type Detector struct{}

// Detect returns made-up user and device information.
func (d *Detector) Detect(ctx context.Context, req *udetect.Request) (*udetect.Response, error) {
	age := rand.Intn(100)
	keywords := []string{"sport", "football", "cars"}[:rand.Intn(3)]
	return &udetect.Response{
		User: &udetect.User{
			UUID:          req.UID,
			SessionID:     req.SessID.String(),
			FingerPrintID: "finger",
			AgeStart:      age,
			AgeEnd:        age + 10,
			Keywords:      strings.Join(keywords, ","),
		},
		Device: &udetect.Device{
			ID:       1,
			Make:     "test",
			Model:    "test",
			ConnType: 1,
			OS:       &udetect.OS{ID: 1, Name: "My OS", Version: "1.2.4-beta"},
			Browser: &udetect.Browser{
				ID:      1,
				Name:    "My Browser",
				Version: "1.0.1",
				IsRobot: 1,
			},
		},
		Geo: &udetect.Geo{
			Country: gogeo.CountryCode2ByString("US"),
			Carrier: &udetect.Carrier{ID: 1, Name: "test", Code: "us-att"},
		},
	}, nil
}
