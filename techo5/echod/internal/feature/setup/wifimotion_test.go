//go:build dot

package setup

import (
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

func TestWifiMotionSection(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	s := drawn(func(w *httptest.ResponseRecorder) { wifiMotionSection(w, "tok") })
	if layout.Donut() {
		if s != "" {
			t.Errorf("the Dot 3 has a Wi-Fi motion section: %s", s)
		}
		return
	}
	for _, part := range []string{"Wi-Fi motion sensor (experimental)", `name="on"`, `name="sens"`, "thirty seconds"} {
		if !strings.Contains(s, part) {
			t.Errorf("the Wi-Fi motion section does not have %s", part)
		}
	}
	if strings.Contains(s, `name="on" value="1" style="width:auto" checked`) {
		t.Error("Wi-Fi motion is checked on a new device")
	}
}

func TestSaveWifiMotion(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	r := httptest.NewRequest("POST", "/setup/save", strings.NewReader(url.Values{
		"on": {"1"}, "sens": {"8"},
	}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if problem := saveWifiMotion(r); problem != "" {
		t.Fatalf("saveWifiMotion: %s", problem)
	}
	m := config.Get().WifiMotion
	if !m.On || m.Sens() != 8 {
		t.Errorf("Wi-Fi motion = %+v", m)
	}
	r = httptest.NewRequest("POST", "/setup/save", strings.NewReader("on=1&sens=11"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if problem := saveWifiMotion(r); !strings.Contains(problem, "1 to 10") {
		t.Errorf("a bad sensitivity was not refused: %q", problem)
	}
}
