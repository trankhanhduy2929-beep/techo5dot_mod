package config

// API is the ESPHome native API's encryption. Off by default: the device's own key is a secret the
// installer writes, and a household that would rather add its Home Assistant without typing one can
// leave it off. The key itself stays in layout.KeyPath; turning encryption off does not delete it, so
// turning it back on can use the same key, and first run still has the identity it was installed with.
type API struct {
	Encrypt bool `json:"encrypt,omitempty"`
}

func defaultAPI() API { return API{Encrypt: false} }

type APIWriter struct{ st *Store }

func (w APIWriter) Encrypt(v bool) error {
	return w.st.Update(func(c *Config) { c.API.Encrypt = v })
}
