package setup

import (
	"net/http"
	"strconv"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

func wifiMotionSummary(m config.WifiMotion) []string {
	if !m.On {
		return []string{"Off"}
	}
	return []string{"On", "Sensitivity " + strconv.Itoa(m.Sens())}
}

// saveWifiMotion stores the switch and the sensitivity together. Only the values this build offers
// are taken; the switch then makes the feature load its module on the next look.
func saveWifiMotion(r *http.Request) string {
	sens, err := strconv.Atoi(r.PostFormValue("sens"))
	if err != nil || sens < config.MinWifiMotionSensitivity || sens > config.MaxWifiMotionSensitivity {
		return "the sensitivity has to be a whole number from 1 to 10"
	}
	m := config.WifiMotion{On: r.PostFormValue("on") != "", Sensitivity: sens}
	if err := config.Set().WifiMotion().Set(m); err != nil {
		return "could not save it: " + err.Error()
	}
	return ""
}
