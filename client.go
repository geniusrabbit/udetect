package udetect

import (
	"context"

	"github.com/demdxx/langlib"
	"github.com/google/uuid"
)

// Request object
type Request struct {
	UDID            string         `json:"udid,omitempty"` // Advertisement Device ID (IDFA, AAID), Identifier for Advertising (IFA)
	UID             uuid.UUID      `json:"uid,omitempty"`
	SessID          uuid.UUID      `json:"sessid,omitempty"`
	IP              string         `json:"ip,omitempty"`
	UA              string         `json:"ua,omitempty"`
	URL             string         `json:"url,omitempty"`
	Ref             string         `json:"r,omitempty"`     // Referer
	DNT             int8           `json:"dnt,omitempty"`   // "1": Do not track
	LMT             int8           `json:"lmt,omitempty"`   // "1": Limit Ad Tracking
	AdBlock         int8           `json:"ab,omitempty"`    // "1": AdBlock is ON
	PrivateBrowsing int8           `json:"pb,omitempty"`    // "1": Private Browsing mode ON
	JS              int8           `json:"js,omitempty"`    //
	Languages       []langlib.Code `json:"langs,omitempty"` // ISO-639-1
	PrimaryLanguage langlib.Code   `json:"lang,omitempty"`  // ISO-639-1
	FlashVer        string         `json:"flver,omitempty"` // Flash version
	Width           int            `json:"w,omitempty"`     // Window in pixels
	Height          int            `json:"h,omitempty"`     // Window in pixels
	Extensions      []Extension    `json:"extensions,omitempty"`
	// ClientHints are optional structured UA hints (Sec-CH-UA*, OpenRTB sua)
	ClientHints *ClientHints `json:"ch,omitempty"`
}

// Response object
type Response struct {
	User   *User   `json:"user"`
	Device *Device `json:"device"`
	Geo    *Geo    `json:"geo"`
}

// Client implementation fordata requests
type Client struct {
	transport Transport
}

// NewClient for udetect API
func NewClient(tr Transport) *Client {
	return &Client{transport: tr}
}

// Detect user data information
func (c *Client) Detect(ctx context.Context, req *Request) (*Response, error) {
	nReq, err := RequestToProto(req)
	if err != nil {
		return nil, err
	}
	resp, err := c.transport.Detect(ctx, nReq)
	if err != nil {
		return nil, err
	}
	return ResponseFromProto(resp, req), nil
}

// Close client connection
func (c *Client) Close() error {
	if c.transport != nil {
		return c.transport.Close()
	}
	return nil
}
