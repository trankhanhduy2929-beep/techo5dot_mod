package voice

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/component"
	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/wakeword"
)

// Voice assistant settings in Home Assistant: the direct pipeline's providers, models, voices and
// API keys, and realtime voice's provider, voice, keys and switch. They are the same settings the
// setup page edits, so a key can be typed in Home Assistant without opening the page. Keys are never
// shown back to Home Assistant: a key field says how many keys are saved and writing a new list
// replaces them whole (one key a line or separated by commas); clearing the field removes them.
//
// The sub-device keeps these out of the main device's long entity list. Changing a setting here is
// kept in config immediately and read by the next turn; the setup page updates these entities when
// it saves through Voice.RefreshSettings.
const (
	voiceAssistantDevice = component.DeviceVoice

	modeHomeAssistant = "Home Assistant"
	modeDirect        = "Direct"

	realtimeOff = "Off"
)

// voiceSettings holds the entities, built once when Home Assistant lists them.
type voiceSettings struct {
	once sync.Once

	mode *esphome.Select

	sttProvider *esphome.Select
	sttEndpoint *esphome.Text
	sttModel    *esphome.Text
	sttLanguage *esphome.Text
	sttKeys     *esphome.Text

	ttsProvider *esphome.Select
	ttsEndpoint *esphome.Text
	ttsModel    *esphome.Text
	ttsVoice    *esphome.Text
	ttsKeys     *esphome.Text

	llmProvider *esphome.Select
	llmEndpoint *esphome.Text
	llmModel    *esphome.Text
	llmKeys     *esphome.Text

	rtProvider *esphome.Select
	rtEndpoint *esphome.Text
	rtModel    *esphome.Text
	rtVoice    *esphome.Select
	rtKeys     *esphome.Text
	rtToken    *esphome.Text
	rtMinutes  *esphome.Number

	slots []*esphome.Switch
}

func base(id, name, icon string) esphome.Base {
	return esphome.Base{ObjectID: id, Name: name, Icon: icon, Category: esphome.CategoryConfig, DeviceID: voiceAssistantDevice}
}

func assistantBase(id, name, icon string, slot int) esphome.Base {
	return esphome.Base{ObjectID: id, Name: name, Icon: icon, Category: esphome.CategoryConfig,
		DeviceID: component.AssistantDevice(slot)}
}

// brainProviderLabel is how Home Assistant shows a direct service's provider name.
func brainProviderLabel(provider string) string {
	switch provider {
	case "wyoming":
		return "Wyoming (faster-whisper / Piper)"
	case "openai":
		return "OpenAI"
	case "groq":
		return "Groq"
	case "google":
		return "Google Cloud"
	case "elevenlabs":
		return "ElevenLabs"
	case "custom":
		return "Custom (OpenAI-compatible)"
	}
	return provider
}

func brainProviderOptions(providers []string) []string {
	out := make([]string, 0, len(providers))
	for _, p := range providers {
		out = append(out, brainProviderLabel(p))
	}
	return out
}

func brainProviderFromLabel(providers []string, label string) (string, bool) {
	for _, p := range providers {
		if brainProviderLabel(p) == label {
			return p, true
		}
	}
	return "", false
}

func realtimeProviderLabel(provider string) string {
	switch provider {
	case "":
		return realtimeOff
	case "openai":
		return "OpenAI"
	case "xai":
		return "xAI (Grok)"
	case "gemini":
		return "Google Gemini Live"
	}
	return provider
}

func realtimeProviderFromLabel(label string) (string, bool) {
	for _, p := range append([]string{""}, config.RealtimeProviders...) {
		if realtimeProviderLabel(p) == label {
			return p, true
		}
	}
	return "", false
}

// keysSummary is what Home Assistant sees for a key list: how many keys are saved, never the keys.
func keysSummary(keys string) string {
	n := len(config.KeyList(keys))
	switch n {
	case 0:
		return ""
	case 1:
		return "1 key saved"
	default:
		return fmt.Sprintf("%d keys saved", n)
	}
}

// cleanKeys is a key list as it is stored: one key a line, spreadable.
func cleanKeys(value string) string {
	return strings.Join(config.KeyList(value), "\n")
}

// singleLine trims value and refuses one with a newline, which no model, voice or address has.
func singleLine(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, "\r\n") {
		return "", false
	}
	return value, true
}

// ensure builds the entities once and assigns their commands.
func (s *voiceSettings) ensure(v *Voice) {
	s.once.Do(func() {
		s.mode = &esphome.Select{Base: base("voice_assistant_mode", "Answered by", "mdi:account-voice"),
			Options: []string{modeHomeAssistant, modeDirect}}
		s.mode.OnCommand = func(label string) {
			var mode config.BrainMode
			switch label {
			case modeHomeAssistant:
				mode = config.BrainHomeAssistant
			case modeDirect:
				mode = config.BrainDirect
			default:
				s.refresh()
				return
			}
			v.changeBrain(func(b *config.Brain) { b.Mode = mode })
		}

		s.sttProvider = &esphome.Select{Base: base("stt_provider", "Speech-to-text provider", "mdi:microphone-message"),
			Options: brainProviderOptions(config.STTProviders)}
		s.sttProvider.OnCommand = func(label string) {
			p, ok := brainProviderFromLabel(config.STTProviders, label)
			if !ok {
				s.refresh()
				return
			}
			v.changeBrain(func(b *config.Brain) { b.STTProvider = p })
		}
		s.sttEndpoint = &esphome.Text{Base: base("stt_endpoint", "Speech-to-text endpoint", "mdi:server-network"), MaxLength: 255}
		s.sttEndpoint.OnCommand = func(value string) {
			v.setText(value, 255, func(b *config.Brain, val string) { b.STT = strings.TrimRight(val, "/") })
		}
		s.sttModel = &esphome.Text{Base: base("stt_model", "Speech-to-text model", "mdi:microphone-message"), MaxLength: 255}
		s.sttModel.OnCommand = func(value string) { v.setText(value, 255, func(b *config.Brain, val string) { b.STTModel = val }) }
		s.sttLanguage = &esphome.Text{Base: base("stt_language", "Speech language", "mdi:translate"), MaxLength: 32}
		s.sttLanguage.OnCommand = func(value string) { v.setText(value, 32, func(b *config.Brain, val string) { b.Language = val }) }
		s.sttKeys = &esphome.Text{Base: base("stt_api_keys", "Speech-to-text API keys (comma-separated)", "mdi:key"), MaxLength: 4096}
		s.sttKeys.OnCommand = func(value string) {
			v.setBrainKeys(value, func() string { return config.Get().Brain.STTKey },
				func(keys string) error { return config.Set().Brain().SetSTTKey(keys) })
		}

		s.ttsProvider = &esphome.Select{Base: base("tts_provider", "Text-to-speech provider", "mdi:speaker-message"),
			Options: brainProviderOptions(config.TTSProviders)}
		s.ttsProvider.OnCommand = func(label string) {
			p, ok := brainProviderFromLabel(config.TTSProviders, label)
			if !ok {
				s.refresh()
				return
			}
			v.changeBrain(func(b *config.Brain) { b.TTSProvider = p })
		}
		s.ttsEndpoint = &esphome.Text{Base: base("tts_endpoint", "Text-to-speech endpoint", "mdi:server-network"), MaxLength: 255}
		s.ttsEndpoint.OnCommand = func(value string) {
			v.setText(value, 255, func(b *config.Brain, val string) { b.TTS = strings.TrimRight(val, "/") })
		}
		s.ttsModel = &esphome.Text{Base: base("tts_model", "Text-to-speech model", "mdi:speaker-message"), MaxLength: 255}
		s.ttsModel.OnCommand = func(value string) { v.setText(value, 255, func(b *config.Brain, val string) { b.TTSModel = val }) }
		s.ttsVoice = &esphome.Text{Base: base("tts_voice", "Text-to-speech voice", "mdi:account-voice"), MaxLength: 255}
		s.ttsVoice.OnCommand = func(value string) { v.setText(value, 255, func(b *config.Brain, val string) { b.Voice = val }) }
		s.ttsKeys = &esphome.Text{Base: base("tts_api_keys", "Text-to-speech API keys (comma-separated)", "mdi:key"), MaxLength: 4096}
		s.ttsKeys.OnCommand = func(value string) {
			v.setBrainKeys(value, func() string { return config.Get().Brain.TTSKey },
				func(keys string) error { return config.Set().Brain().SetTTSKey(keys) })
		}

		s.llmProvider = &esphome.Select{Base: base("llm_provider", "Chat provider", "mdi:robot"),
			Options: brainProviderOptions(config.LLMProviders)}
		s.llmProvider.OnCommand = func(label string) {
			p, ok := brainProviderFromLabel(config.LLMProviders, label)
			if !ok {
				s.refresh()
				return
			}
			v.changeBrain(func(b *config.Brain) { b.LLMProvider = p })
		}
		s.llmEndpoint = &esphome.Text{Base: base("llm_endpoint", "Chat endpoint", "mdi:server-network"), MaxLength: 255}
		s.llmEndpoint.OnCommand = func(value string) {
			v.setText(value, 255, func(b *config.Brain, val string) { b.LLM = strings.TrimRight(val, "/") })
		}
		s.llmModel = &esphome.Text{Base: base("llm_model", "Chat model", "mdi:robot"), MaxLength: 255}
		s.llmModel.OnCommand = func(value string) { v.setText(value, 255, func(b *config.Brain, val string) { b.Model = val }) }
		s.llmKeys = &esphome.Text{Base: base("llm_api_keys", "Chat API keys (comma-separated)", "mdi:key"), MaxLength: 4096}
		s.llmKeys.OnCommand = func(value string) {
			v.setBrainKeys(value, func() string { return config.Get().Brain.Key },
				func(keys string) error { return config.Set().Brain().SetKey(keys) })
		}

		s.rtProvider = &esphome.Select{Base: base("realtime_provider", "Realtime provider", "mdi:account-voice"),
			Options: []string{realtimeOff, "OpenAI", "xAI (Grok)", "Google Gemini Live"}}
		s.rtProvider.OnCommand = func(label string) {
			p, ok := realtimeProviderFromLabel(label)
			if !ok {
				s.refresh()
				return
			}
			v.changeRealtime(func(rt *config.Realtime) { rt.Provider = p })
		}
		s.rtEndpoint = &esphome.Text{Base: base("realtime_endpoint", "Realtime relay", "mdi:server-network"), MaxLength: 255}
		s.rtEndpoint.OnCommand = func(value string) {
			val, ok := singleLine(value)
			if !ok {
				s.refresh()
				return
			}
			v.changeRealtime(func(rt *config.Realtime) { rt.Endpoint = val })
		}
		s.rtModel = &esphome.Text{Base: base("realtime_model", "Realtime model", "mdi:robot"), MaxLength: 255}
		s.rtModel.OnCommand = func(value string) {
			val, ok := singleLine(value)
			if !ok {
				s.refresh()
				return
			}
			v.changeRealtime(func(rt *config.Realtime) { rt.Model = val })
		}
		s.rtVoice = &esphome.Select{Base: base("realtime_voice", "Realtime voice", "mdi:account-voice")}
		s.rtVoice.OnCommand = func(label string) {
			// A preset option's label, Provider default, or the raw name of a custom voice.
			v.changeRealtime(func(rt *config.Realtime) { rt.Voice = config.RealtimeVoiceFromLabel(label) })
		}
		s.rtKeys = &esphome.Text{Base: base("realtime_api_keys", "Realtime API keys (comma-separated)", "mdi:key"), MaxLength: 4096}
		s.rtKeys.OnCommand = func(value string) {
			v.setRealtimeKeys(value)
		}
		s.rtToken = &esphome.Text{Base: base("realtime_mcp_token", "Home Assistant MCP token", "mdi:key-variant"), MaxLength: 4096}
		s.rtToken.OnCommand = func(value string) { v.setMCPToken(value) }
		s.rtMinutes = &esphome.Number{Base: base("realtime_minutes", "Realtime minutes a day", "mdi:timer-outline"),
			Min: 1, Max: float64(config.MaxDailyMinutes), Step: 1, Unit: "min", Mode: esphome.NumberBox}
		s.rtMinutes.OnCommand = func(value float32) {
			n := int(value)
			if float32(n) != value || n < 1 || n > config.MaxDailyMinutes {
				s.refresh()
				return
			}
			v.changeRealtime(func(rt *config.Realtime) { rt.DailyMinutes = n })
		}

		for n := range wakeword.Slots {
			slot := n
			sw := &esphome.Switch{Base: assistantBase(fmt.Sprintf("realtime_slot_%d", n+1), "Realtime voice", "mdi:account-voice", n)}
			sw.OnCommand = func(on bool) {
				if err := config.Set().Wake(slot).Realtime(on); err != nil {
					slog.Warn("voice: realtime voice could not be chosen for a wake word", "slot", slot+1, "err", err)
				}
				s.refresh()
			}
			s.slots = append(s.slots, sw)
		}

		s.refresh()
	})
}

// changeBrain applies fn to the current Brain and saves it, preserving keys for services whose
// provider and address did not change (BrainWriter.Set's rule), then refreshes the entities.
func (v *Voice) changeBrain(fn func(*config.Brain)) {
	b := config.Get().Brain
	fn(&b)
	if err := config.Set().Brain().Set(b); err != nil {
		slog.Warn("voice: saving the assistant settings failed", "err", err)
	}
	v.settings.refresh()
}

// changeRealtime applies fn to the current Realtime and saves it; changing the provider or relay
// clears the key, as config.RealtimeWriter.Set does, and refresh updates the key count shown.
func (v *Voice) changeRealtime(fn func(*config.Realtime)) {
	rt := config.Get().Realtime
	fn(&rt)
	if err := config.Set().Realtime().Set(rt.Provider, rt.Endpoint, rt.Model, rt.Voice, rt.DailyMinutes); err != nil {
		slog.Warn("voice: saving realtime voice settings failed", "err", err)
	}
	v.settings.refresh()
}

// setText is a single-line text field of the direct assistant.
func (v *Voice) setText(value string, maxLen int, apply func(*config.Brain, string)) {
	val, ok := singleLine(value)
	if !ok || len(val) > maxLen {
		v.settings.refresh()
		return
	}
	v.changeBrain(func(b *config.Brain) { apply(b, val) })
}

// setBrainKeys saves a multi-key field; a value equal to the count shown is the unchanged state Home
// Assistant echoed back, so it is no-op rather than a key named "2 keys saved".
func (v *Voice) setBrainKeys(value string, current func() string, save func(string) error) {
	if value == keysSummary(current()) {
		return
	}
	if err := save(cleanKeys(value)); err != nil {
		slog.Warn("voice: saving API keys failed", "err", err)
	}
	v.settings.refresh()
}

// setRealtimeKeys saves realtime voice's key list.
func (v *Voice) setRealtimeKeys(value string) {
	current := config.Get().Realtime.Key
	if value == keysSummary(current) {
		return
	}
	if err := config.Set().Realtime().SetKey(cleanKeys(value)); err != nil {
		slog.Warn("voice: saving realtime API keys failed", "err", err)
	}
	v.settings.refresh()
}

// setMCPToken saves or clears realtime voice's Home Assistant MCP token. "saved" is the summary Home
// Assistant shows; writing it back changes nothing, while an empty value removes the token.
func (v *Voice) setMCPToken(value string) {
	current := config.Get().Realtime.MCPToken
	summary := ""
	if current != "" {
		summary = "saved"
	}
	if value == summary {
		return
	}
	if _, ok := singleLine(value); !ok {
		v.settings.refresh()
		return
	}
	value = strings.TrimSpace(value)
	if err := config.Set().Realtime().SetMCPToken(value); err != nil {
		slog.Warn("voice: saving the Home Assistant MCP token failed", "err", err)
	}
	v.settings.refresh()
}

// refresh shows the saved settings in every entity. Keys and the token are shown only as a summary.
func (s *voiceSettings) refresh() {
	if s.mode == nil {
		return
	}
	c := config.Get()
	b, rt := c.Brain, c.Realtime

	if b.Mode == config.BrainDirect {
		s.mode.Set(modeDirect)
	} else {
		s.mode.Set(modeHomeAssistant)
	}

	s.sttProvider.Set(brainProviderLabel(b.STTProviderName()))
	s.sttEndpoint.Set(b.STT)
	s.sttModel.Set(b.STTModel)
	s.sttLanguage.Set(b.Language)
	s.sttKeys.Set(keysSummary(b.STTKey))

	s.ttsProvider.Set(brainProviderLabel(b.TTSProviderName()))
	s.ttsEndpoint.Set(b.TTS)
	s.ttsModel.Set(b.TTSModel)
	s.ttsVoice.Set(b.Voice)
	s.ttsKeys.Set(keysSummary(b.TTSKey))

	s.llmProvider.Set(brainProviderLabel(b.LLMProviderName()))
	s.llmEndpoint.Set(b.LLM)
	s.llmModel.Set(b.Model)
	s.llmKeys.Set(keysSummary(b.Key))

	s.rtProvider.Set(realtimeProviderLabel(rt.Provider))
	s.rtEndpoint.Set(rt.Endpoint)
	s.rtModel.Set(rt.Model)
	opts := config.RealtimeVoices(rt.Voice)
	s.rtVoice.SetOptions(opts)
	s.rtVoice.Set(config.RealtimeVoiceLabel(rt.Voice))
	s.rtKeys.Set(keysSummary(rt.Key))
	if rt.MCPToken != "" {
		s.rtToken.Set("saved")
	} else {
		s.rtToken.Set("")
	}
	s.rtMinutes.Set(float32(rt.Daily()))

	for n, sw := range s.slots {
		on := n < len(c.Wake.Words) && c.Wake.Words[n].Realtime
		sw.Set(on)
	}
}

// settingsEntities builds (the first time) and returns the voice assistant entities.
func (v *Voice) settingsEntities() []esphome.Entity {
	v.settings.ensure(v)
	v.settings.refresh()
	out := make([]esphome.Entity, 0, 24)
	for _, e := range []esphome.Entity{
		v.settings.mode,
		v.settings.sttProvider, v.settings.sttEndpoint, v.settings.sttModel, v.settings.sttLanguage, v.settings.sttKeys,
		v.settings.ttsProvider, v.settings.ttsEndpoint, v.settings.ttsModel, v.settings.ttsVoice, v.settings.ttsKeys,
		v.settings.llmProvider, v.settings.llmEndpoint, v.settings.llmModel, v.settings.llmKeys,
		v.settings.rtProvider, v.settings.rtEndpoint, v.settings.rtModel, v.settings.rtVoice, v.settings.rtKeys,
		v.settings.rtToken, v.settings.rtMinutes,
	} {
		out = append(out, e)
	}
	for _, sw := range v.settings.slots {
		out = append(out, sw)
	}
	return out
}

// RefreshSettings updates the voice assistant entities after the setup page saved the same settings.
func RefreshSettings() {
	if shared != nil {
		shared.settings.ensure(shared)
		shared.settings.refresh()
	}
}
