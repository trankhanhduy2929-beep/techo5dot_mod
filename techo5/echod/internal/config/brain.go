package config

import (
	"fmt"
	"net/url"
	"strings"
)

// Brain is where a turn's speech and answer come from when they do not come from Home Assistant: the
// direct pipeline (feature/voice/direct.go). Speech to text and text to speech are Wyoming servers
// (faster-whisper and Piper, as Home Assistant itself uses), or OpenAI, Groq, Google, ElevenLabs or
// an OpenAI-compatible endpoint of one's own; the answer is a chat model behind an OpenAI-style
// endpoint (llama.cpp's server, Ollama, and so on), which acts through the device's own abilities as
// tools. Empty Mode is Home Assistant's Assist pipeline, as always, and empty providers keep the
// Wyoming servers earlier setups used.
type Brain struct {
	Mode BrainMode `json:"mode,omitempty"`

	// STT and TTS are the Wyoming server's host:port, or a cloud provider's base address. Empty uses
	// the provider's own address. STTModel and TTSModel name the model where a provider needs one;
	// STTKey and TTSKey are its keys, secrets never shown again once saved.
	STTProvider string `json:"stt_provider,omitempty"`
	STT         string `json:"stt,omitempty"`
	STTModel    string `json:"stt_model,omitempty"`
	STTKey      string `json:"stt_key,omitempty"`

	TTSProvider string `json:"tts_provider,omitempty"`
	TTS         string `json:"tts,omitempty"`
	TTSModel    string `json:"tts_model,omitempty"`
	TTSKey      string `json:"tts_key,omitempty"`

	// Voice is the speaking voice: a Piper voice like en_US-lessac-medium, an OpenAI voice, a
	// Google voice name, or an ElevenLabs voice id.
	Voice string `json:"voice,omitempty"`
	// Language is what the speech is in, for the recognizer and a voice that needs it; empty is
	// English.
	Language string `json:"language,omitempty"`

	// LLMProvider is a preset for LLM, or custom for the address typed there. LLM is the chat
	// endpoint's base, like http://192.168.1.20:8080/v1, and Model the model to ask for (a server
	// with one model ignores it). Key is sent as a bearer token when set; it is a secret, never
	// shown again once saved.
	LLMProvider string `json:"llm_provider,omitempty"`
	LLM         string `json:"llm,omitempty"`
	Model       string `json:"model,omitempty"`
	Key         string `json:"key,omitempty"`

	// Search is a SearXNG server's address, like http://192.168.1.20:8888, with its JSON format on: the
	// model looks things up there and reads the pages it finds. Empty is no looking anything up.
	Search string `json:"search,omitempty"`

	// Reader is a page reader's address (tools/page-reader), like http://192.168.1.20:8891: a browser
	// that loads a page the model wants to read when the page has no text until its scripts run, or
	// turns away a plain request. Empty is reading pages as they come.
	Reader string `json:"reader,omitempty"`

	// News is the household's own news updates, one a line: a name, then the address of its podcast
	// feed, like "City Radio https://example.com/news.xml". The first is the one played when no source
	// is named. Empty is only the built-in ones (assistant/news.go), and asking which.
	News string `json:"news,omitempty"`

	// Prompt is added to the device's own instructions to the model: a name, a tone, what the
	// household wants it to know.
	Prompt string `json:"prompt,omitempty"`

	// ReplyPlayer is a Home Assistant media_player entity id that the assistant's spoken replies play
	// on instead of this device's speaker. Empty is this device's own speaker.
	ReplyPlayer string `json:"reply_player,omitempty"`
}

// RepliesElsewhere is whether the assistant's replies are to play on another media player rather than
// this device's speaker.
func (b Brain) RepliesElsewhere() bool { return b.ReplyPlayer != "" }

// ValidReplyPlayer cleans up an entity id typed for Brain.ReplyPlayer and says whether it is one: empty
// (this device's speaker) or media_player. followed by lowercase letters, digits and underscores.
func ValidReplyPlayer(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", true
	}
	name, ok := strings.CutPrefix(s, "media_player.")
	if !ok || name == "" {
		return s, false
	}
	for _, r := range name {
		if r != '_' && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return s, false
		}
	}
	return s, true
}

type BrainMode string

const (
	BrainHomeAssistant BrainMode = ""
	BrainDirect        BrainMode = "direct"
)

// The services a direct turn can use. Wyoming is the first because it is the one earlier setups have;
// custom is an OpenAI-compatible endpoint of one's own, for LiteLLM, LocalAI and the like.
var (
	STTProviders = []string{"wyoming", "openai", "groq", "google", "elevenlabs", "custom"}
	TTSProviders = []string{"wyoming", "openai", "groq", "google", "elevenlabs", "custom"}
	LLMProviders = []string{"custom", "openai", "groq", "google"}
)

func known(provider string, providers []string) bool {
	for _, p := range providers {
		if provider == p {
			return true
		}
	}
	return false
}

// STTProviderName is the service speech to text goes to, Wyoming for an empty provider.
func (b Brain) STTProviderName() string {
	if b.STTProvider == "" {
		return "wyoming"
	}
	return b.STTProvider
}

// TTSProviderName is the service text to speech goes to, Wyoming for an empty provider.
func (b Brain) TTSProviderName() string {
	if b.TTSProvider == "" {
		return "wyoming"
	}
	return b.TTSProvider
}

// LLMProviderName is the chat model's preset, custom for an empty one (the address in LLM).
func (b Brain) LLMProviderName() string {
	if b.LLMProvider == "" {
		return "custom"
	}
	return b.LLMProvider
}

// STTServer is where speech to text is asked: the address typed, or the provider's own.
func (b Brain) STTServer() string {
	if b.STT != "" {
		return b.STT
	}
	switch b.STTProviderName() {
	case "openai":
		return "https://api.openai.com/v1"
	case "groq":
		return "https://api.groq.com/openai/v1"
	case "google":
		return "https://speech.googleapis.com"
	case "elevenlabs":
		return "https://api.elevenlabs.io"
	}
	return ""
}

// TTSServer is where text to speech is asked: the address typed, or the provider's own.
func (b Brain) TTSServer() string {
	if b.TTS != "" {
		return b.TTS
	}
	switch b.TTSProviderName() {
	case "openai":
		return "https://api.openai.com/v1"
	case "groq":
		return "https://api.groq.com/openai/v1"
	case "google":
		return "https://texttospeech.googleapis.com"
	case "elevenlabs":
		return "https://api.elevenlabs.io"
	}
	return ""
}

// LLMServer is the chat endpoint's base: the provider's own, unless LLM names another.
func (b Brain) LLMServer() string {
	if b.LLM != "" {
		return b.LLM
	}
	switch b.LLMProviderName() {
	case "openai":
		return "https://api.openai.com/v1"
	case "groq":
		return "https://api.groq.com/openai/v1"
	case "google":
		return "https://generativelanguage.googleapis.com/v1beta/openai"
	}
	return ""
}

// LLMModel is the model asked for: the one typed, or the provider's everyday default so a key alone
// is enough to set it up.
func (b Brain) LLMModel() string {
	if b.Model != "" {
		return b.Model
	}
	switch b.LLMProviderName() {
	case "openai":
		return "gpt-4o-mini"
	case "groq":
		return "llama-3.3-70b-versatile"
	case "google":
		return "gemini-2.5-flash"
	}
	return ""
}

// KeyList is a key field as keys: one a line, or separated by commas or semicolons. An old setup
// with one key is still one key, and a cloud service with no key is one empty attempt for a custom
// endpoint that needs none.
func KeyList(s string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, line := range strings.FieldsFunc(s, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	}) {
		key := strings.TrimSpace(line)
		if key != "" && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	return out
}

// STTKeys is the speech-to-text keys entered, in the order they are tried.
func (b Brain) STTKeys() []string { return KeyList(b.STTKey) }

// TTSKeys is the text-to-speech keys entered, in the order they are tried.
func (b Brain) TTSKeys() []string { return KeyList(b.TTSKey) }

// LLMKeys is the chat model's keys entered, in the order they are tried.
func (b Brain) LLMKeys() []string { return KeyList(b.Key) }

// STTReady is whether speech to text has what it needs.
func (b Brain) STTReady() bool {
	p := b.STTProviderName()
	if !known(p, STTProviders) {
		return false
	}
	switch p {
	case "wyoming", "custom":
		return b.STT != ""
	default:
		return b.STTKey != ""
	}
}

// TTSReady is whether text to speech has what it needs.
func (b Brain) TTSReady() bool {
	p := b.TTSProviderName()
	if !known(p, TTSProviders) {
		return false
	}
	switch p {
	case "wyoming", "custom":
		return b.TTS != ""
	default:
		return b.TTSKey != ""
	}
}

// LLMReady is whether the chat model has what it needs.
func (b Brain) LLMReady() bool {
	p := b.LLMProviderName()
	if !known(p, LLMProviders) {
		return false
	}
	if p == "custom" {
		return b.LLM != ""
	}
	return b.Key != ""
}

// Direct is whether turns go to the direct pipeline, and it is set up enough to run one.
func (b Brain) Direct() bool {
	return b.Mode == BrainDirect && b.STTReady() && b.TTSReady() && b.LLMReady()
}

type BrainWriter struct{ st *Store }

// Set replaces everything but the keys and the reply player, which their own setters change: a form
// that shows a key as "set" and posts nothing for it must not clear it. A key stays only while its
// service and address do; pointing speech or the model somewhere else asks for that service's key
// again, rather than sending the old one to a new address.
func (w BrainWriter) Set(b Brain) error {
	return w.st.Update(func(c *Config) {
		sameSTT := c.Brain.STTProviderName() == b.STTProviderName() && c.Brain.STTServer() == b.STTServer()
		sameTTS := c.Brain.TTSProviderName() == b.TTSProviderName() && c.Brain.TTSServer() == b.TTSServer()
		sameLLM := c.Brain.LLMProviderName() == b.LLMProviderName() && c.Brain.LLMServer() == b.LLMServer()
		key, sttKey, ttsKey, player := c.Brain.Key, c.Brain.STTKey, c.Brain.TTSKey, c.Brain.ReplyPlayer
		if !sameLLM {
			key = ""
		}
		if !sameSTT {
			sttKey = ""
		}
		if !sameTTS {
			ttsKey = ""
		}
		c.Brain = b
		c.Brain.Key, c.Brain.STTKey, c.Brain.TTSKey = key, sttKey, ttsKey
		c.Brain.ReplyPlayer = player
	})
}

// SetVoice changes the speaking voice alone ("" for the server's default), so a choice on the screen
// cannot undo a setup page save made at the same moment.
func (w BrainWriter) SetVoice(voice string) error {
	return w.st.Update(func(c *Config) { c.Brain.Voice = voice })
}

// SetReplyPlayer chooses where replies play: "" for this device, or a media_player entity id. An id
// that is not one is refused.
func (w BrainWriter) SetReplyPlayer(id string) error {
	id, ok := ValidReplyPlayer(id)
	if !ok {
		return fmt.Errorf("not a media_player entity id, like media_player.kitchen_dot")
	}
	return w.st.Update(func(c *Config) { c.Brain.ReplyPlayer = id })
}

func (w BrainWriter) SetKey(key string) error {
	return w.st.Update(func(c *Config) { c.Brain.Key = key })
}

// SetSTTKey changes the speech-to-text key alone; an empty key removes it.
func (w BrainWriter) SetSTTKey(key string) error {
	return w.st.Update(func(c *Config) { c.Brain.STTKey = key })
}

// SetTTSKey changes the text-to-speech key alone; an empty key removes it.
func (w BrainWriter) SetTTSKey(key string) error {
	return w.st.Update(func(c *Config) { c.Brain.TTSKey = key })
}

// NewsSource is one news update the assistant can play: a name, and its podcast feed.
type NewsSource struct{ Name, Feed string }

// NewsSources reads News: one source a line, a name and then the feed's address. Blank lines are
// skipped; a line that is not a name and an address is an error, saying which.
func (b Brain) NewsSources() ([]NewsSource, error) {
	var out []NewsSource
	for i, line := range strings.Split(b.News, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		feed := f[len(f)-1]
		u, err := url.Parse(feed)
		if len(f) < 2 || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("line %d is not a name and then a feed's address, like City Radio https://example.com/news.xml", i+1)
		}
		out = append(out, NewsSource{Name: strings.Join(f[:len(f)-1], " "), Feed: feed})
	}
	return out, nil
}
