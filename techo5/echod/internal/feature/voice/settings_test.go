package voice

import (
	"path/filepath"
	"strings"
	"testing"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/component"
	"github.com/HuskerMinion/techo5/echod/internal/config"
)

func settingsByID(t *testing.T, v *Voice) map[string]esphome.Entity {
	t.Helper()
	out := map[string]esphome.Entity{}
	for _, e := range v.settingsEntities() {
		out[e.Object()] = e
	}
	return out
}

// The voice assistant page carries the direct pipeline and realtime settings, on its own sub-device;
// keys are listed as a count, writing several keys saves them all, and changing provider clears the
// old key as the setup page does.
func TestVoiceAssistantEntities(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	_ = config.Set().Wake(1).ID("hey_jarvis")
	v := &Voice{}
	ents := settingsByID(t, v)
	for _, id := range []string{"voice_assistant_mode", "stt_provider", "stt_api_keys", "tts_voice", "tts_api_keys",
		"llm_provider", "llm_api_keys", "realtime_provider", "realtime_voice", "realtime_api_keys", "realtime_minutes",
		"realtime_slot_1", "realtime_slot_2"} {
		if _, ok := ents[id]; !ok {
			t.Errorf("missing %s", id)
		}
	}
	for _, id := range []string{"stt_provider", "stt_api_keys", "realtime_provider", "realtime_voice", "realtime_minutes"} {
		if got := deviceID(ents[id]); got != component.DeviceVoice {
			t.Errorf("%s is on sub-device %d, want %d", id, got, component.DeviceVoice)
		}
	}
	for n := range 2 {
		if got := deviceID(ents["realtime_slot_"+string(rune('1'+n))]); got != component.AssistantDevice(n) {
			t.Errorf("realtime slot %d is on sub-device %d", n+1, got)
		}
	}

	mode := ents["voice_assistant_mode"].(*esphome.Select)
	mode.OnCommand(modeDirect)
	if config.Get().Brain.Mode != config.BrainDirect || mode.Get() != modeDirect {
		t.Fatalf("mode %q / %q", config.Get().Brain.Mode, mode.Get())
	}

	sttProv := ents["stt_provider"].(*esphome.Select)
	sttProv.OnCommand(brainProviderLabel("openai"))
	if config.Get().Brain.STTProviderName() != "openai" {
		t.Fatalf("stt provider %q", config.Get().Brain.STTProviderName())
	}
	sttKeys := ents["stt_api_keys"].(*esphome.Text)
	sttKeys.OnCommand("sk-one, sk-two\nsk-three")
	if got := config.Get().Brain.STTKeys(); len(got) != 3 || sttKeys.Get() != "3 keys saved" {
		t.Fatalf("keys %v, shown %q", got, sttKeys.Get())
	}
	if strings.Contains(sttKeys.Get(), "sk-one") {
		t.Fatal("a key is shown to Home Assistant")
	}
	// Changing provider asks for its key again and the count follows.
	sttProv.OnCommand(brainProviderLabel("groq"))
	if config.Get().Brain.STTKey != "" || sttKeys.Get() != "" {
		t.Fatalf("provider change kept %q / %q", config.Get().Brain.STTKey, sttKeys.Get())
	}
	// Writing the summary back is not a key named "3 keys saved".
	sttKeys.OnCommand("sk-four,sk-five")
	sttKeys.OnCommand("2 keys saved")
	if got := config.Get().Brain.STTKeys(); len(got) != 2 {
		t.Fatalf("summary overwrote keys: %v", got)
	}

	rtProv := ents["realtime_provider"].(*esphome.Select)
	rtProv.OnCommand("Google Gemini Live")
	if config.Get().Realtime.Provider != "gemini" {
		t.Fatalf("realtime provider %q", config.Get().Realtime.Provider)
	}
	rtVoice := ents["realtime_voice"].(*esphome.Select)
	ok := false
	for _, o := range rtVoice.Options {
		if o == "Google Gemini · Kore" {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("Gemini voices not offered: %v", rtVoice.Options)
	}
	rtVoice.OnCommand("Google Gemini · Kore")
	if config.Get().Realtime.Voice != "Kore" || rtVoice.Get() != "Google Gemini · Kore" {
		t.Fatalf("voice %q / %q", config.Get().Realtime.Voice, rtVoice.Get())
	}
	rtKeys := ents["realtime_api_keys"].(*esphome.Text)
	rtKeys.OnCommand("g-one, g-two")
	if got := config.Get().Realtime.RealtimeKeys(); len(got) != 2 || rtKeys.Get() != "2 keys saved" {
		t.Fatalf("realtime keys %v / %q", got, rtKeys.Get())
	}
	rtToken := ents["realtime_mcp_token"].(*esphome.Text)
	rtToken.OnCommand("ha-token")
	if config.Get().Realtime.MCPToken != "ha-token" || rtToken.Get() != "saved" {
		t.Fatalf("token %q / %q", config.Get().Realtime.MCPToken, rtToken.Get())
	}
	rtToken.OnCommand("")
	if config.Get().Realtime.MCPToken != "" || rtToken.Get() != "" {
		t.Fatalf("token not cleared: %q", config.Get().Realtime.MCPToken)
	}

	slot := ents["realtime_slot_1"].(*esphome.Switch)
	slot.OnCommand(true)
	if !config.Get().Wake.Slot(0).Realtime || !slot.Get() {
		t.Fatal("realtime slot 1 did not turn on")
	}
	slot.OnCommand(false)
	if config.Get().Wake.Slot(0).Realtime || slot.Get() {
		t.Fatal("realtime slot 1 did not turn off")
	}
}

func deviceID(e esphome.Entity) uint32 {
	switch v := e.(type) {
	case *esphome.Select:
		return v.DeviceID
	case *esphome.Text:
		return v.DeviceID
	case *esphome.Switch:
		return v.DeviceID
	case *esphome.Number:
		return v.DeviceID
	}
	return 0
}
