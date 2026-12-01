package setup

import (
	"fmt"
	"html"
	"net/http"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/buttons"
)

// buttonsSection is what the action button's second and third press do (config.Buttons). It is only
// on a device that has the button; a Show's or a Spot's presses are taps and holds on its screen.
func buttonsSection(w http.ResponseWriter, token string) {
	if !buttons.Has(buttons.Action) {
		return
	}
	b := config.Get().Buttons
	sectionOpen(w, "buttons", "Action button", buttonsSummary(b)...)
	fmt.Fprint(w, `<form method="post" action="/setup/save">`)
	hidden(w, token, "buttons")
	buttonChoice(w, "double", "Two presses", b.Double)
	buttonChoice(w, "triple", "Three presses", b.Triple)
	fmt.Fprint(w, `<p class="note">Two presses start the radio kept on the device, and stop what is playing;
	  three presses are free. A third press is also seen as two: while the three-press action is set, the
	  two-press action waits about half a second to tell the two apart.</p>
	 <p><button type="submit">Save</button></p></form>`)
	sectionClose(w)
}

func buttonChoice(w http.ResponseWriter, name, label string, chosen config.ButtonAction) {
	fmt.Fprintf(w, `<label for="%s">%s</label><select id="%s" name="%s">`, name, label, name, name)
	for _, a := range config.ButtonActions() {
		sel := ""
		if a == chosen {
			sel = " selected"
		}
		fmt.Fprintf(w, `<option value="%s"%s>%s</option>`, html.EscapeString(string(a)), sel, html.EscapeString(a.Label()))
	}
	fmt.Fprint(w, `</select>`)
}

func buttonsSummary(b config.Buttons) []string {
	return []string{"Two presses: " + b.Double.Label(), "Three presses: " + b.Triple.Label()}
}

// saveButtons stores both choices. They are one setting about one button, so a bad one refuses both
// rather than leaving one saved and the other not.
func saveButtons(r *http.Request) string {
	double := config.ButtonAction(r.PostFormValue("double"))
	triple := config.ButtonAction(r.PostFormValue("triple"))
	switch {
	case !double.Valid():
		return "that is not an action this device has for two presses"
	case !triple.Valid():
		return "that is not an action this device has for three presses"
	}
	if err := config.Set().Buttons().Set(config.Buttons{Double: double, Triple: triple}); err != nil {
		return "could not save it: " + err.Error()
	}
	return ""
}
