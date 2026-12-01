package config

import "testing"

// A device that has never been set keeps the press it always had: two taps of the action button start
// the radio. Three taps are free until somebody chooses one.
func TestButtonShortcutsDefaultToRadio(t *testing.T) {
	st := load(t)
	got := st.Get().Buttons
	if got.Double != ButtonRadio || got.Triple != ButtonNone {
		t.Fatalf("buttons = %+v, want the radio on two presses and nothing on three", got)
	}

	if err := st.Set().Buttons().Set(Buttons{Double: ButtonPlayPause, Triple: ButtonLight}); err != nil {
		t.Fatalf("saving the buttons: %v", err)
	}
	got = st.Get().Buttons
	if got.Double != ButtonPlayPause || got.Triple != ButtonLight {
		t.Errorf("buttons = %+v", got)
	}
}

// Every action has a name, and nothing else is one.
func TestButtonActions(t *testing.T) {
	for _, a := range ButtonActions() {
		if a.Label() == "" {
			t.Errorf("%q has no label", a)
		}
		if !a.Valid() {
			t.Errorf("%q is listed but not valid", a)
		}
	}
	if ButtonAction("nonsense").Valid() {
		t.Error("an action this build does not have is valid")
	}
}
