package udetect

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDeviceTypeString(t *testing.T) {
	cases := []struct {
		value DeviceType
		name  string
	}{
		{DeviceTypeUnknown, "unknown"},
		{DeviceTypeMobile, "mobile"},
		{DeviceTypePC, "pc"},
		{DeviceTypeTV, "tv"},
		{DeviceTypePhone, "phone"},
		{DeviceTypeTablet, "tablet"},
		{DeviceTypeConnected, "connected"},
		{DeviceTypeSetTopBox, "settopbox"},
		{DeviceTypeWatch, "watch"},
		{DeviceTypeGlasses, "glasses"},
		{DeviceTypeOOH, "ooh"},
		{DeviceType(42), "42"},
	}
	for _, tc := range cases {
		if got := tc.value.String(); got != tc.name {
			t.Fatalf("%d String() = %q, want %q", tc.value, got, tc.name)
		}
	}
}

func TestDeviceTypeJSON(t *testing.T) {
	raw, err := json.Marshal(DeviceTypeMobile)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `"mobile"` {
		t.Fatalf("marshal = %s", raw)
	}

	var got DeviceType
	if err := json.Unmarshal([]byte(`"PC"`), &got); err != nil {
		t.Fatal(err)
	}
	if got != DeviceTypePC {
		t.Fatalf("name = %s", got)
	}
	if err := json.Unmarshal([]byte(`4`), &got); err != nil {
		t.Fatal(err)
	}
	if got != DeviceTypePhone {
		t.Fatalf("number = %s", got)
	}
	if err := json.Unmarshal([]byte(`null`), &got); err != nil {
		t.Fatal(err)
	}
	if got != DeviceTypeUnknown {
		t.Fatalf("null = %s", got)
	}
	if err := json.Unmarshal([]byte(`"nope"`), &got); err == nil {
		t.Fatal("unknown name was accepted")
	}

	body, err := json.Marshal(Device{DeviceType: DeviceTypeTablet})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"devicetype":"tablet"`) {
		t.Fatalf("device = %s", body)
	}
	empty, err := json.Marshal(Device{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(empty), "devicetype") {
		t.Fatalf("empty device = %s", empty)
	}
}
