package setup

import (
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/buttons"
)

// The choices list every action, and the saved one is the one shown.
func TestButtonChoicesOfferEveryAction(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	s := drawn(func(w *httptest.ResponseRecorder) {
		buttonChoice(w, "double", "Two presses", config.ButtonRadio)
	})
	if !strings.Contains(s, `<option value="radio" selected>Radio on/off</option>`) {
		t.Errorf("the radio is not the chosen action: %s", s)
	}
	for _, a := range config.ButtonActions() {
		if !strings.Contains(s, `<option value="`+string(a)+`"`) {
			t.Errorf("%q is not offered: %s", a, s)
		}
	}
}

// Both presses are saved together; a value this build does not have refuses both.
func TestSaveButtons(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))

	r := httptest.NewRequest("POST", "/setup/save", strings.NewReader(url.Values{
		"double": {"play_pause"}, "triple": {"light"},
	}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if problem := saveButtons(r); problem != "" {
		t.Fatalf("saveButtons: %s", problem)
	}
	got := config.Get().Buttons
	if got.Double != config.ButtonPlayPause || got.Triple != config.ButtonLight {
		t.Errorf("buttons = %+v", got)
	}

	r = httptest.NewRequest("POST", "/setup/save", strings.NewReader("double=nonsense&triple=light"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if problem := saveButtons(r); !strings.Contains(problem, "two presses") {
		t.Errorf("a bad action was not refused: %q", problem)
	}
	if got := config.Get().Buttons; got.Double != config.ButtonPlayPause {
		t.Errorf("a refused save changed the buttons: %+v", got)
	}
}

// The section is the action button's, so a device without one has nothing to show.
func TestButtonsSectionOnlyWhereThereIsAnActionButton(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	s := drawn(func(w *httptest.ResponseRecorder) { buttonsSection(w, "tok") })
	if buttons.Has(buttons.Action) {
		if !strings.Contains(s, "Action button") || !strings.Contains(s, `name="triple"`) {
			t.Errorf("the section is missing on a device with an action button: %s", s)
		}
		return
	}
	if s != "" {
		t.Errorf("a device with no action button has a section: %s", s)
	}
}
