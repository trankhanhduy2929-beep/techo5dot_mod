//go:build dot

package setup

import (
	"fmt"
	"html"
	"net/http"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

// wifiMotionSection is the Dot 2's and Echo 2nd gen's Wi-Fi radio as a motion sensor: the kernel
// module hooks the Wi-Fi driver and the feature reads its /proc, so it is only on those boards.
func wifiMotionSection(w http.ResponseWriter, token string) {
	if layout.Donut() {
		return // the Dot 3's driver needs another module, which this image does not carry
	}
	m := config.Get().WifiMotion
	sectionOpen(w, "wifimotion", "Wi-Fi motion", wifiMotionSummary(m)...)
	fmt.Fprint(w, `<form method="post" action="/setup/save">`)
	hidden(w, token, "wifimotion")
	checked := ""
	if m.On {
		checked = " checked"
	}
	fmt.Fprintf(w, `<p><label><input type="checkbox" name="on" value="1" style="width:auto"%s>
	  Wi-Fi motion sensor (experimental)</label></p>
	 <label for="sens">Sensitivity</label><select id="sens" name="sens">`, checked)
	for i := config.MinWifiMotionSensitivity; i <= config.MaxWifiMotionSensitivity; i++ {
		sel := ""
		if i == m.Sens() {
			sel = " selected"
		}
		label := fmt.Sprintf("%d", i)
		switch i {
		case config.MinWifiMotionSensitivity:
			label = "1 (only somebody crossing the path)"
		case config.DefaultWifiMotionSensitivity:
			label = "5 (the measured midpoint)"
		case config.MaxWifiMotionSensitivity:
			label = "10 (twitchy: about an empty room's scatter)"
		}
		fmt.Fprintf(w, `<option value="%d"%s>%s</option>`, i, sel, html.EscapeString(label))
	}
	fmt.Fprint(w, `</select>
	 <p class="note">The Wi-Fi radio sees somebody walking between the device and the access point as
	  a jump in the level of the frames it receives. It is movement, not presence: somebody keeping
	  still does not show, and motion stays on for thirty seconds after the last step. The kernel
	  module loads the first time this is switched on; nothing is written to the flash afterwards.</p>
	 <p><button type="submit">Save</button></p></form>`)
	sectionClose(w)
}
