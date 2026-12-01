package api

import (
	"fmt"
	"log/slog"
	"strings"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// Encrypts is whether the API serves with a key, for first run (it finishes once a Home Assistant
// has added the device, with or without one).
func (a *API) Encrypts() bool { return config.Get().API.Encrypt }

// StoredKey is the key in the key file as base64, empty when there is none. It is what the setup page
// shows and what turning encryption back on uses; it is not necessarily the key in force (off, the
// API is plaintext).
func (a *API) StoredKey() string {
	k, err := loadPSK(keyFile)
	if err != nil || k.IsZero() {
		return ""
	}
	return k.String()
}

// SetKey saves a key from the setup page. With encryption on it is served from now on; off, it is
// kept for when somebody turns encryption on. A key that is not 32 bytes of base64 is refused and
// nothing changes.
func (a *API) SetKey(s string) error {
	k, err := esphome.ParsePSK(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("the key has to be 32 bytes of base64")
	}
	if err := writePSK(keyFile, k); err != nil {
		return err
	}
	if config.Get().API.Encrypt {
		a.mu.Lock()
		a.nextPSK = nil
		a.useKey(&k)
		a.mu.Unlock()
		a.Reconnect()
	}
	return nil
}

// SetEncrypt turns the API's key on or off. Off serves plaintext: Home Assistant adds the device with
// nothing to type, and anything on the network can control it. On serves the stored key, generating
// one if the device has none. It reconnects, so a Home Assistant already connected has to be told the
// new key (or that there is none).
func (a *API) SetEncrypt(on bool) error {
	var k *esphome.PSK
	if on {
		p, err := loadPSK(keyFile)
		if err != nil {
			return err
		}
		if p.IsZero() {
			g, err := esphome.GeneratePSK()
			if err != nil {
				return err
			}
			if err := writePSK(keyFile, g); err != nil {
				return err
			}
			p = &g
		}
		k = p
	}
	if err := config.Set().API().Encrypt(on); err != nil {
		return err
	}
	a.mu.Lock()
	a.nextPSK = nil
	a.useKey(k)
	a.mu.Unlock()
	a.Reconnect()
	slog.Info("api encryption", "on", on)
	return nil
}
