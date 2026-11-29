package udetect

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// DeviceType object declaration
type DeviceType int

// RTB 5.17 Device Type
const (
	DeviceTypeUnknown   DeviceType = 0
	DeviceTypeMobile    DeviceType = 1
	DeviceTypePC        DeviceType = 2
	DeviceTypeTV        DeviceType = 3
	DeviceTypePhone     DeviceType = 4
	DeviceTypeTablet    DeviceType = 5
	DeviceTypeConnected DeviceType = 6
	DeviceTypeSetTopBox DeviceType = 7
	DeviceTypeWatch     DeviceType = 8
	DeviceTypeGlasses   DeviceType = 9
	DeviceTypeOOH       DeviceType = 10
)

var deviceTypeNames = [...]string{
	DeviceTypeUnknown:   "unknown",
	DeviceTypeMobile:    "mobile",
	DeviceTypePC:        "pc",
	DeviceTypeTV:        "tv",
	DeviceTypePhone:     "phone",
	DeviceTypeTablet:    "tablet",
	DeviceTypeConnected: "connected",
	DeviceTypeSetTopBox: "settopbox",
	DeviceTypeWatch:     "watch",
	DeviceTypeGlasses:   "glasses",
	DeviceTypeOOH:       "ooh",
}

// String returns the device type name. A code outside the list is its decimal number.
func (t DeviceType) String() string {
	if t >= 0 && int(t) < len(deviceTypeNames) {
		return deviceTypeNames[t]
	}
	return strconv.Itoa(int(t))
}

// MarshalJSON writes the device type name.
func (t DeviceType) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

// UnmarshalJSON reads a name or the OpenRTB number. null and "" are unknown.
func (t *DeviceType) UnmarshalJSON(data []byte) error {
	if t == nil {
		return fmt.Errorf("udetect.DeviceType: unmarshal into nil")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*t = DeviceTypeUnknown
		return nil
	}
	if data[0] == '"' {
		var name string
		if err := json.Unmarshal(data, &name); err != nil {
			return err
		}
		parsed, err := parseDeviceType(name)
		if err != nil {
			return err
		}
		*t = parsed
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("udetect.DeviceType: %w", err)
	}
	*t = DeviceType(n)
	return nil
}

func parseDeviceType(name string) (DeviceType, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return DeviceTypeUnknown, nil
	}
	for i, item := range deviceTypeNames {
		if strings.EqualFold(item, name) {
			return DeviceType(i), nil
		}
	}
	n, err := strconv.Atoi(name)
	if err != nil {
		return 0, fmt.Errorf("udetect.DeviceType: unknown value %q", name)
	}
	return DeviceType(n), nil
}

// ParseDeviceType parses a device type name ("phone", "tablet", ...) or an
// OpenRTB number. An empty name is unknown.
func ParseDeviceType(name string) (DeviceType, error) {
	return parseDeviceType(name)
}
