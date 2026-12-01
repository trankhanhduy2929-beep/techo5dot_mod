package setup

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/api"
)

// apiSection is the ESPHome API's encryption: off by default, so a Home Assistant adds the device
// with nothing to type. The key is the one the installer wrote (or a new one typed here); off leaves
// it in place for when it is turned back on.
func apiSection(w http.ResponseWriter, token string) {
	c := config.Get().API
	key := api.Get().StoredKey()
	sectionOpen(w, "api", "Home Assistant API", apiSummary(c, key)...)
	fmt.Fprint(w, `<form method="post" action="/setup/save">`)
	hidden(w, token, "api")
	checked := ""
	if c.Encrypt {
		checked = " checked"
	}
	fmt.Fprintf(w, `<p><label><input type="checkbox" name="encrypt" value="1" style="width:auto"%s>
	  Encrypt the API with a key</label></p>
	 <label for="apikey">Key (base64, 32 bytes)</label>
	 <input id="apikey" name="key" value="%s" autocomplete="off" spellcheck="false">
	 <p class="note">Off (the default) serves the API without encryption: Home Assistant adds the
	  device with nothing to type, and anything on your network can control it. On serves the key
	  above, which Home Assistant asks for; leave the field empty when turning it on and a new key is
	  made. Changing this drops the connection: tell Home Assistant the new key, or remove and add the
	  device again.</p>
	 <p class="note">The key is kept even while this is off, so turning it on again uses the same one.
	  It is the same key the installer printed and the first-run page shows.</p>
	 <p><button type="submit">Save</button></p></form>`,
		checked, html.EscapeString(key))
	sectionClose(w)
}

func apiSummary(c config.API, key string) []string {
	if !c.Encrypt {
		return []string{"No key", "Plaintext on your network"}
	}
	if key == "" {
		return []string{"Encrypted", "A key is made when saved"}
	}
	return []string{"Encrypted"}
}

func saveAPI(r *http.Request) string {
	encrypt := r.PostFormValue("encrypt") != ""
	key := strings.TrimSpace(r.PostFormValue("key"))
	if encrypt && key == "" {
		k, err := esphome.GeneratePSK()
		if err != nil {
			return "could not make a key: " + err.Error()
		}
		key = k.String()
	}
	if key != "" {
		if err := api.Get().SetKey(key); err != nil {
			return err.Error()
		}
	}
	if err := api.Get().SetEncrypt(encrypt); err != nil {
		return "could not save it: " + err.Error()
	}
	return ""
}
