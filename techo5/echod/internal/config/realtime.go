package config

import "time"

// Realtime is speech-to-speech voice (feature/voice, lib/realtime): a wake word slot chosen for it is
// answered by a model at OpenAI, xAI or Google, the voice going to them as it is heard and the answer
// coming back as speech. Nothing uses it until a slot is chosen for it (WakeWord.Realtime), on the setup
// page; Home Assistant has no switch for it.
type Realtime struct {
	Provider string `json:"provider,omitempty"` // openai, xai or gemini
	// Key holds the provider's API key, or several keys one a line (KeyList): when one says the
	// key ran out of credit, was refused or is rate limited, the next is tried.
	Key string `json:"key,omitempty"`
	// Endpoint is a relay on the home network to use in place of the provider's own address, which can
	// hold the key itself.
	Endpoint string `json:"endpoint,omitempty"`
	Model    string `json:"model,omitempty"`
	Voice    string `json:"voice,omitempty"`

	// MCPToken is a Home Assistant token, of a user of its own with no administrator rights, for Home
	// Assistant's MCP server: the house's tools, as Assist has them. Empty offers the model the device's
	// own tools only.
	MCPToken string `json:"mcp_token,omitempty"`

	// DailyMinutes is the most minutes a day realtime sessions may be open, which the provider bills by;
	// zero is DefaultDailyMinutes. UsedDay and UsedSeconds are this day's, by the device's clock.
	DailyMinutes int    `json:"daily_minutes,omitempty"`
	UsedDay      string `json:"used_day,omitempty"`
	UsedSeconds  int    `json:"used_seconds,omitempty"`
}

const (
	DefaultDailyMinutes = 30
	MaxDailyMinutes     = 600
)

// Providers that realtime voice speaks.
var RealtimeProviders = []string{"openai", "xai", "gemini"}

// RealtimeVoicePreset is one speaking voice a provider offers. The first voice of each provider is
// the one the device uses when none is chosen.
type RealtimeVoicePreset struct {
	Provider, Voice, Label string
}

// realtimeVoicePresets are the voices shown in the setup page's list, Home Assistant's select and the
// voice picker: the defaults the codecs name, then each provider's prebuilt voices (Gemini Live's
// thirty, OpenAI Realtime's ten, xAI's five). A provider may add voices later; the setup page's field
// also accepts a name typed by hand.
var realtimeVoicePresets = []RealtimeVoicePreset{
	{Provider: "openai", Voice: "marin", Label: "OpenAI · marin (default)"},
	{Provider: "openai", Voice: "alloy", Label: "OpenAI · alloy"},
	{Provider: "openai", Voice: "ash", Label: "OpenAI · ash"},
	{Provider: "openai", Voice: "ballad", Label: "OpenAI · ballad"},
	{Provider: "openai", Voice: "cedar", Label: "OpenAI · cedar"},
	{Provider: "openai", Voice: "coral", Label: "OpenAI · coral"},
	{Provider: "openai", Voice: "echo", Label: "OpenAI · echo"},
	{Provider: "openai", Voice: "sage", Label: "OpenAI · sage"},
	{Provider: "openai", Voice: "shimmer", Label: "OpenAI · shimmer"},
	{Provider: "openai", Voice: "verse", Label: "OpenAI · verse"},
	{Provider: "xai", Voice: "Ara", Label: "xAI · Ara (default)"},
	{Provider: "xai", Voice: "Eve", Label: "xAI · Eve"},
	{Provider: "xai", Voice: "Leo", Label: "xAI · Leo"},
	{Provider: "xai", Voice: "Rex", Label: "xAI · Rex"},
	{Provider: "xai", Voice: "Sal", Label: "xAI · Sal"},
	{Provider: "gemini", Voice: "Puck", Label: "Google Gemini · Puck (default)"},
	{Provider: "gemini", Voice: "Zephyr", Label: "Google Gemini · Zephyr"},
	{Provider: "gemini", Voice: "Charon", Label: "Google Gemini · Charon"},
	{Provider: "gemini", Voice: "Kore", Label: "Google Gemini · Kore"},
	{Provider: "gemini", Voice: "Fenrir", Label: "Google Gemini · Fenrir"},
	{Provider: "gemini", Voice: "Leda", Label: "Google Gemini · Leda"},
	{Provider: "gemini", Voice: "Orus", Label: "Google Gemini · Orus"},
	{Provider: "gemini", Voice: "Aoede", Label: "Google Gemini · Aoede"},
	{Provider: "gemini", Voice: "Callirrhoe", Label: "Google Gemini · Callirrhoe"},
	{Provider: "gemini", Voice: "Autonoe", Label: "Google Gemini · Autonoe"},
	{Provider: "gemini", Voice: "Enceladus", Label: "Google Gemini · Enceladus"},
	{Provider: "gemini", Voice: "Iapetus", Label: "Google Gemini · Iapetus"},
	{Provider: "gemini", Voice: "Umbriel", Label: "Google Gemini · Umbriel"},
	{Provider: "gemini", Voice: "Algieba", Label: "Google Gemini · Algieba"},
	{Provider: "gemini", Voice: "Despina", Label: "Google Gemini · Despina"},
	{Provider: "gemini", Voice: "Erinome", Label: "Google Gemini · Erinome"},
	{Provider: "gemini", Voice: "Algenib", Label: "Google Gemini · Algenib"},
	{Provider: "gemini", Voice: "Rasalgethi", Label: "Google Gemini · Rasalgethi"},
	{Provider: "gemini", Voice: "Laomedeia", Label: "Google Gemini · Laomedeia"},
	{Provider: "gemini", Voice: "Achernar", Label: "Google Gemini · Achernar"},
	{Provider: "gemini", Voice: "Alnilam", Label: "Google Gemini · Alnilam"},
	{Provider: "gemini", Voice: "Schedar", Label: "Google Gemini · Schedar"},
	{Provider: "gemini", Voice: "Gacrux", Label: "Google Gemini · Gacrux"},
	{Provider: "gemini", Voice: "Pulcherrima", Label: "Google Gemini · Pulcherrima"},
	{Provider: "gemini", Voice: "Achird", Label: "Google Gemini · Achird"},
	{Provider: "gemini", Voice: "Zubenelgenubi", Label: "Google Gemini · Zubenelgenubi"},
	{Provider: "gemini", Voice: "Vindemiatrix", Label: "Google Gemini · Vindemiatrix"},
	{Provider: "gemini", Voice: "Sadachbia", Label: "Google Gemini · Sadachbia"},
	{Provider: "gemini", Voice: "Sadaltager", Label: "Google Gemini · Sadaltager"},
	{Provider: "gemini", Voice: "Sulafat", Label: "Google Gemini · Sulafat"},
}

// RealtimeVoiceDefaultLabel is the select's option for using the provider's own default voice.
const RealtimeVoiceDefaultLabel = "Provider default"

// RealtimeVoicePresets returns the preset voices in display order.
func RealtimeVoicePresets() []RealtimeVoicePreset {
	return append([]RealtimeVoicePreset(nil), realtimeVoicePresets...)
}

// RealtimeVoices returns the select's options: the default, then every preset voice, and extra (the
// saved voice) as a label of its own when it is not one of them, so a custom voice stays shown.
func RealtimeVoices(extra string) []string {
	out := []string{RealtimeVoiceDefaultLabel}
	for _, p := range realtimeVoicePresets {
		out = append(out, p.Label)
	}
	if extra != "" && !contains(out, RealtimeVoiceLabel(extra)) {
		out = append(out, RealtimeVoiceLabel(extra))
	}
	return out
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// RealtimeVoiceLabel is what a saved voice is called in a select: the preset's label, the raw name for
// a custom one, or the default label when none is chosen.
func RealtimeVoiceLabel(voice string) string {
	if voice == "" {
		return RealtimeVoiceDefaultLabel
	}
	for _, p := range realtimeVoicePresets {
		if p.Voice == voice {
			return p.Label
		}
	}
	return voice
}

// RealtimeVoiceFromLabel turns a select's option back into the voice name; Default is empty.
func RealtimeVoiceFromLabel(label string) string {
	if label == "" || label == RealtimeVoiceDefaultLabel {
		return ""
	}
	for _, p := range realtimeVoicePresets {
		if p.Label == label {
			return p.Voice
		}
	}
	return label
}

// RealtimeKeys is the provider keys entered, in the order they are tried.
func (r Realtime) RealtimeKeys() []string { return KeyList(r.Key) }

// Ready is whether realtime voice can be used: a provider, and a key or an endpoint of its own.
func (r Realtime) Ready() bool {
	known := false
	for _, p := range RealtimeProviders {
		known = known || r.Provider == p
	}
	return known && (len(r.RealtimeKeys()) > 0 || r.Endpoint != "")
}

// Daily is the day's cap in minutes.
func (r Realtime) Daily() int {
	if r.DailyMinutes <= 0 {
		return DefaultDailyMinutes
	}
	return min(r.DailyMinutes, MaxDailyMinutes)
}

// SecondsLeft is how many seconds of the day's cap are left on the day of now.
func (r Realtime) SecondsLeft(now time.Time) int {
	used := 0
	if r.UsedDay == now.Format(time.DateOnly) {
		used = r.UsedSeconds
	}
	return max(r.Daily()*60-used, 0)
}

type RealtimeWriter struct{ st *Store }

// Set sets everything but the key and the token, which only SetKey and SetMCPToken change: a form that
// shows them empty does not clear them by being saved.
func (w RealtimeWriter) Set(provider, endpoint, model, voice string, dailyMinutes int) error {
	return w.st.Update(func(c *Config) {
		r := &c.Realtime
		if r.Provider != provider || r.Endpoint != endpoint {
			// Another provider or another relay: the key was for the one before, and is not sent on.
			r.Key = ""
		}
		r.Provider, r.Endpoint, r.Model, r.Voice = provider, endpoint, model, voice
		r.DailyMinutes = min(max(dailyMinutes, 0), MaxDailyMinutes)
	})
}

func (w RealtimeWriter) SetKey(key string) error {
	return w.st.Update(func(c *Config) { c.Realtime.Key = key })
}

func (w RealtimeWriter) SetMCPToken(token string) error {
	return w.st.Update(func(c *Config) { c.Realtime.MCPToken = token })
}

// Used adds seconds to the day's count, starting it over on a new day.
func (w RealtimeWriter) Used(seconds int, now time.Time) error {
	return w.st.Update(func(c *Config) {
		day := now.Format(time.DateOnly)
		if c.Realtime.UsedDay != day {
			c.Realtime.UsedDay, c.Realtime.UsedSeconds = day, 0
		}
		c.Realtime.UsedSeconds += max(seconds, 0)
	})
}

// Realtime chooses realtime voice for this slot, or its usual assistant.
func (w WakeWriter) Realtime(on bool) error {
	// A slot with no wake word is not made for it: it would be one with no word to wake it. The first
	// is there whether or not it has been written.
	if w.slot < 0 {
		return errSlot(w.slot)
	}
	none := false
	conflict := false
	err := w.st.Update(func(c *Config) {
		switch {
		case on && w.slot < len(c.Wake.Words) && c.Wake.Words[w.slot].CallContact != "":
			conflict = true
		case w.slot > 0 && w.slot < len(c.Wake.Words) && on && c.Wake.Words[w.slot].ID == "":
			none = true // a slot with no word in it: nothing would wake it
		case w.slot < len(c.Wake.Words):
			c.Wake.Words[w.slot].Realtime = on
		case w.slot == 0:
			c.Wake.Words = append(c.Wake.Words, DefaultWakeWord())
			c.Wake.Words[0].Realtime = on
		default:
			none = true
		}
	})
	if err == nil && conflict {
		return errWakeMode
	}
	if err == nil && none {
		err = errSlot(w.slot)
	}
	return err
}
