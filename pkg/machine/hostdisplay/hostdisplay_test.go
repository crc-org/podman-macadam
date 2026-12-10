//go:build linux

package hostdisplay

import "testing"

func TestUIAvailable(t *testing.T) {
	tests := []struct {
		name    string
		display string
		wayland string
		want    bool
	}{
		{name: "no display detected", want: false},
		{name: "x11 display set", display: ":0", want: true},
		{name: "wayland display set", wayland: "wayland-1", want: true},
		{name: "both set", display: ":0", wayland: "wayland-1", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DISPLAY", tt.display)
			t.Setenv("WAYLAND_DISPLAY", tt.wayland)
			if got := UIAvailable(); got != tt.want {
				t.Errorf("UIAvailable() = %v, want %v", got, tt.want)
			}
		})
	}
}
