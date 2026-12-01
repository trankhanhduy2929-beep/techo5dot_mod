//go:build !dot

package setup

import "net/http"

// wifiMotionSection has nothing to show where there is no Wi-Fi motion module.
func wifiMotionSection(http.ResponseWriter, string) {}
