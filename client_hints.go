package udetect

// BrandVersion is one entry of a brand list (Sec-CH-UA,
// Sec-CH-UA-Full-Version-List, OpenRTB device.sua.browsers).
type BrandVersion struct {
	Brand   string `json:"brand,omitempty"`
	Version string `json:"ver,omitempty"` // dotted version, for example "124" or "124.0.6367.91"
}

// ClientHints carries User-Agent Client Hints for a request: the Sec-CH-UA*
// headers, OpenRTB 2.6 device.sua, or SDK device fields. They describe the
// same user agent as the UA string but are not frozen, so a detector prefers
// them over the UA where they are set.
type ClientHints struct {
	// Brands from Sec-CH-UA-Full-Version-List when present, else Sec-CH-UA.
	// GREASE entries may be included; detectors skip them.
	Brands          []BrandVersion `json:"brands,omitempty"`
	Platform        string         `json:"platform,omitempty"`         // Sec-CH-UA-Platform, e.g. "Windows", "Android", "macOS"
	PlatformVersion string         `json:"platform_version,omitempty"` // Sec-CH-UA-Platform-Version, e.g. "15.0.0"
	Mobile          *bool          `json:"mobile,omitempty"`           // Sec-CH-UA-Mobile; nil when unknown
	Model           string         `json:"model,omitempty"`            // Sec-CH-UA-Model, or OpenRTB device.model
	Make            string         `json:"make,omitempty"`             // OpenRTB device.make (no Client Hint carries it)
	Architecture    string         `json:"arch,omitempty"`             // Sec-CH-UA-Arch
	Bitness         string         `json:"bitness,omitempty"`          // Sec-CH-UA-Bitness
}

// IsEmpty reports whether no hint is set.
func (h *ClientHints) IsEmpty() bool {
	return h == nil || (len(h.Brands) == 0 && h.Platform == "" && h.PlatformVersion == "" &&
		h.Mobile == nil && h.Model == "" && h.Make == "" && h.Architecture == "" && h.Bitness == "")
}
