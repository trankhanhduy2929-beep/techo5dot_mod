package setup

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

func saveRT(v url.Values) string {
	r := httptest.NewRequest(http.MethodPost, "/setup/save", strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return saves["realtime"](r)
}

func TestRealtimeForm(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	if p := saveRT(url.Values{"provider": {"openai"}, "key": {"sk-secret"}, "mcp": {"ha-secret"}, "minutes": {"20"},
		"slot0": {"yes"}}); p != "" {
		t.Fatal(p)
	}
	rt := config.Get().Realtime
	if rt.Key != "sk-secret" || rt.MCPToken != "ha-secret" || rt.Daily() != 20 || !config.Get().Wake.Words[0].Realtime {
		t.Fatalf("%+v", rt)
	}
	// Saved again as shown, with the key and token empty: both kept; the slot unticked.
	if p := saveRT(url.Values{"provider": {"openai"}, "minutes": {"20"}}); p != "" {
		t.Fatal(p)
	}
	if rt := config.Get().Realtime; rt.Key != "sk-secret" || rt.MCPToken != "ha-secret" || config.Get().Wake.Words[0].Realtime {
		t.Fatalf("%+v", rt)
	}

	w := httptest.NewRecorder()
	realtimeSection(w, "token")
	body := w.Body.String()
	if strings.Contains(body, "sk-secret") || strings.Contains(body, "ha-secret") {
		t.Fatal("the page shows the key or the token")
	}
	if !strings.Contains(body, "sends what you say, as audio, to\n\t OpenAI") && !strings.Contains(body, "OpenAI, while you speak") {
		t.Error("the page does not say where the voice goes")
	}
	if !strings.Contains(body, "They bill for it") {
		t.Error("the page does not say it is billed")
	}
	if !strings.Contains(body, `list="rtvoices"`) || !strings.Contains(body, `value="Puck" label="Google Gemini · Puck (default)"`) {
		t.Error("the voice field has no list of provider voices")
	}
	if !strings.Contains(body, "Google Gemini Live") {
		t.Error("the provider list does not name Gemini Live")
	}

	// Several keys may be entered at once, one a line or separated by commas.
	if p := saveRT(url.Values{"provider": {"openai"}, "minutes": {"20"}, "key": {"sk-one\nsk-two, sk-three"}}); p != "" {
		t.Fatal(p)
	}
	if got := config.Get().Realtime.RealtimeKeys(); len(got) != 3 || got[0] != "sk-one" || got[2] != "sk-three" {
		t.Fatalf("keys %v", got)
	}

	for name, v := range map[string]url.Values{
		"a provider that is not one": {"provider": {"someone"}, "minutes": {"20"}},
		"an http relay":              {"provider": {"openai"}, "endpoint": {"http://relay"}, "minutes": {"20"}},
		"a ws:// relay":              {"provider": {"openai"}, "endpoint": {"ws://relay"}, "minutes": {"20"}},
		"a relay with a login":       {"provider": {"openai"}, "endpoint": {"wss://u:p@relay"}, "minutes": {"20"}},
		"no minutes":                 {"provider": {"openai"}, "minutes": {"0"}},
		"too many minutes":           {"provider": {"openai"}, "minutes": {"601"}},
	} {
		if saveRT(v) == "" {
			t.Errorf("%s was taken", name)
		}
	}
	if got := strings.Join(config.Get().Realtime.RealtimeKeys(), ","); got != "sk-one,sk-two,sk-three" {
		t.Errorf("a refused form changed the keys: %q", got)
	}

	// Another provider: the key was for the one before, and goes.
	_ = saveRT(url.Values{"provider": {"gemini"}, "minutes": {"20"}})
	if config.Get().Realtime.Key != "" {
		t.Error("the key went on to another provider")
	}
}
