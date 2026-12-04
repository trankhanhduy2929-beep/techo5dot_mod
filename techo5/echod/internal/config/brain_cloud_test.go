package config

import (
	"strings"
	"testing"
)

// A direct turn with cloud services is ready with their keys, not with an empty address; a Wyoming
// turn still needs the address it always did, and a custom endpoint may be keyless.
func TestBrainCloudServices(t *testing.T) {
	b := Brain{
		Mode: BrainDirect, STTProvider: "openai", STTKey: "sk", TTSProvider: "elevenlabs", TTSKey: "el",
		Voice: "voice-1", LLMProvider: "groq", Key: "gsk",
	}
	if !b.Direct() {
		t.Fatal("a complete cloud brain is not ready")
	}
	if got := b.STTServer(); got != "https://api.openai.com/v1" {
		t.Errorf("STT server %q", got)
	}
	if got := b.TTSServer(); got != "https://api.elevenlabs.io" {
		t.Errorf("TTS server %q", got)
	}
	if got := b.LLMServer(); got != "https://api.groq.com/openai/v1" {
		t.Errorf("LLM server %q", got)
	}

	b.STTKey = ""
	if b.Direct() {
		t.Error("speech to text without a key is ready")
	}
	b.STTProvider = "custom"
	b.STT = "http://192.0.2.1/v1"
	if !b.Direct() {
		t.Error("a custom keyless speech-to-text endpoint is not ready")
	}

	b.TTSProvider = "wyoming"
	b.TTS = ""
	b.TTSKey = ""
	if b.Direct() {
		t.Error("Wyoming text to speech without an address is ready")
	}
	b.TTS = "192.0.2.2:10200"
	b.LLMProvider = "custom"
	b.LLM = ""
	b.Key = ""
	if b.Direct() {
		t.Error("a custom chat model without an address is ready")
	}
	b.LLM = "http://192.0.2.3:8080/v1"
	if !b.Direct() {
		t.Error("a keyless custom chat endpoint is not ready")
	}
}

// Changing a service's address asks for its key again; changing only its model does not.
func TestBrainWriterKeepsAKeyOnlyForItsService(t *testing.T) {
	st := testStore(t)
	if err := st.Set().Brain().Set(Defaults().Brain); err != nil {
		t.Fatal(err)
	}
	if err := st.Set().Brain().Set(Brain{STTProvider: "openai", STTKey: "", LLMProvider: "groq"}); err != nil {
		t.Fatal(err)
	}
	// Set preserves the key only when the provider and address are unchanged; this is a new one.
	if got := st.Get().Brain.STTKey; got != "" {
		t.Errorf("a new speech service kept a key: %q", got)
	}
	if err := st.Set().Brain().SetSTTKey("sk-1"); err != nil {
		t.Fatal(err)
	}
	if err := st.Set().Brain().Set(Brain{STTProvider: "openai", LLMProvider: "groq"}); err != nil {
		t.Fatal(err)
	}
	if got := st.Get().Brain.STTKey; got != "sk-1" {
		t.Errorf("the same speech service lost its key: %q", got)
	}
	if err := st.Set().Brain().Set(Brain{STTProvider: "groq", LLMProvider: "groq"}); err != nil {
		t.Fatal(err)
	}
	if got := st.Get().Brain.STTKey; got != "" {
		t.Errorf("a changed speech service kept its key: %q", got)
	}
}

// A key field is a list: one a line or separated by commas, and an empty model chooses the
// provider's everyday one.
func TestKeysAndDefaultModels(t *testing.T) {
	b := Brain{Key: "sk-one\nsk-two,sk-three; sk-two", Model: ""}
	if got := strings.Join(b.LLMKeys(), ","); got != "sk-one,sk-two,sk-three" {
		t.Errorf("keys %q", got)
	}
	for provider, want := range map[string]string{
		"openai": "gpt-4o-mini", "groq": "llama-3.3-70b-versatile", "google": "gemini-2.5-flash",
	} {
		b.LLMProvider = provider
		if got := b.LLMModel(); got != want {
			t.Errorf("%s's model %q, want %q", provider, got, want)
		}
	}
	b.Model = "mine"
	if b.LLMModel() != "mine" {
		t.Error("a typed model was not used")
	}
}
