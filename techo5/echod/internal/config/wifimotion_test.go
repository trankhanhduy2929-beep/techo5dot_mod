package config

import "testing"

// Wi-Fi motion is off until asked for, and a new device starts at the measured midpoint.
func TestWifiMotionDefaults(t *testing.T) {
	st := load(t)
	m := st.Get().WifiMotion
	if m.On {
		t.Error("a new device has Wi-Fi motion on")
	}
	if got := m.Sens(); got != DefaultWifiMotionSensitivity {
		t.Errorf("sensitivity = %d, want %d", got, DefaultWifiMotionSensitivity)
	}
	if err := st.Set().WifiMotion().Set(WifiMotion{On: true, Sensitivity: 10}); err != nil {
		t.Fatalf("saving Wi-Fi motion: %v", err)
	}
	m = st.Get().WifiMotion
	if !m.On || m.Sens() != 10 {
		t.Errorf("Wi-Fi motion = %+v", m)
	}
	if err := st.Set().WifiMotion().Set(WifiMotion{On: true, Sensitivity: 0}); err != nil {
		t.Fatalf("saving Wi-Fi motion: %v", err)
	}
	if got := st.Get().WifiMotion.Sens(); got != DefaultWifiMotionSensitivity {
		t.Errorf("zero sensitivity saved as %d, want the default", got)
	}
}
