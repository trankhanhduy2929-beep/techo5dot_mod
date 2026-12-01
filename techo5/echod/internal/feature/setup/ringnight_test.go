package setup

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// The ring card has both of the ring's own behaviours, and the night dim is on by a new device.
func TestRingSectionOffersTheNightDim(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	s := drawn(func(w *httptest.ResponseRecorder) { ringWaitSection(w, "tok") })
	for _, part := range []string{`name="walk"`, `name="dim"`, "Dim the ring in a dark room"} {
		if !strings.Contains(s, part) {
			t.Errorf("the ring section does not have %s", part)
		}
	}
	if !strings.Contains(s, `name="dim" value="1" style="width:auto" checked`) {
		t.Errorf("the night dim is not checked by default: %s", s)
	}
}
