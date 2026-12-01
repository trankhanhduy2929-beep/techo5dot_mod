package config

// WifiMotion is the Wi-Fi radio as a motion sensor: the receive level of the frames from the access
// point scatters when somebody walks between it and the device. It is experimental and off until
// switched on; it needs the kernel module from tools/linux/kmod on the Dot 2 and Echo 2nd gen.
type WifiMotion struct {
	On bool `json:"on,omitempty"`

	// Sensitivity is 1 (only somebody crossing the path) to 10 (about what an empty room scatters, so
	// twitchy); 5 is the measured midpoint. Zero is the default, for a config written before it.
	Sensitivity int `json:"sensitivity,omitempty"`
}

const (
	MinWifiMotionSensitivity     = 1
	MaxWifiMotionSensitivity     = 10
	DefaultWifiMotionSensitivity = 5
)

// Sens is the sensitivity in range, the default for zero or a value from elsewhere.
func (m WifiMotion) Sens() int {
	switch {
	case m.Sensitivity < MinWifiMotionSensitivity:
		return DefaultWifiMotionSensitivity
	case m.Sensitivity > MaxWifiMotionSensitivity:
		return MaxWifiMotionSensitivity
	}
	return m.Sensitivity
}

func defaultWifiMotion() WifiMotion {
	return WifiMotion{Sensitivity: DefaultWifiMotionSensitivity}
}

type WifiMotionWriter struct{ st *Store }

// Set saves both choices at once: they are one feature.
func (w WifiMotionWriter) Set(v WifiMotion) error {
	v.Sensitivity = v.Sens()
	return w.st.Update(func(c *Config) { c.WifiMotion = v })
}
