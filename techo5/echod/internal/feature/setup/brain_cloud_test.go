package setup

import (
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

func brainPost(values url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/setup/save", strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	_ = r.ParseForm()
	if problem := saveBrain(r); problem != "" {
		w.WriteHeader(400)
		_, _ = w.WriteString(problem)
	}
	return w
}

func TestDirectCloudBrainSaves(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	w := brainPost(url.Values{
		"mode":        {"direct"},
		"sttprovider": {"openai"},
		"sttkey":      {"sk-stt"},
		"sttmodel":    {"whisper-1"},
		"ttsprovider": {"elevenlabs"},
		"ttskey":      {"el-tts"},
		"ttsmodel":    {"eleven_multilingual_v2"},
		"voice":       {"voice-1"},
		"llmprovider": {"groq"},
		"key":         {"gsk-llm"},
		"model":       {"llama-3.3-70b-versatile"},
		"language":    {"vi"},
	})
	if w.Code != 200 {
		t.Fatalf("save refused: %s", w.Body.String())
	}
	b := config.Get().Brain
	if !b.Direct() {
		t.Fatalf("saved brain is not ready: %+v", b)
	}
	if b.STTKey != "sk-stt" || b.TTSKey != "el-tts" || b.Key != "gsk-llm" {
		t.Errorf("keys not saved: %+v", b)
	}
	if b.STTServer() != "https://api.openai.com/v1" || b.TTSServer() != "https://api.elevenlabs.io" ||
		b.LLMServer() != "https://api.groq.com/openai/v1" {
		t.Errorf("servers: %q %q %q", b.STTServer(), b.TTSServer(), b.LLMServer())
	}
}

func TestDirectCloudBrainRefusesAMissingKey(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	w := brainPost(url.Values{
		"mode":        {"direct"},
		"sttprovider": {"openai"},
		"ttsprovider": {"openai"},
		"llmprovider": {"openai"},
		"voice":       {"alloy"},
	})
	if w.Code == 200 {
		t.Fatal("a cloud brain with no keys was saved")
	}
}

func TestDirectCloudBrainSavesSeveralKeys(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	w := brainPost(url.Values{
		"mode":        {"direct"},
		"sttprovider": {"openai"},
		"sttkey":      {"sk-stt-1\nsk-stt-2"},
		"ttsprovider": {"openai"},
		"ttskey":      {"sk-tts-1, sk-tts-2"},
		"llmprovider": {"groq"},
		"key":         {"gsk-1\ngsk-2"},
		"language":    {"vi"},
	})
	if w.Code != 200 {
		t.Fatalf("save refused: %s", w.Body.String())
	}
	b := config.Get().Brain
	if !b.Direct() {
		t.Fatalf("saved brain is not ready: %+v", b)
	}
	if len(b.STTKeys()) != 2 || len(b.TTSKeys()) != 2 || len(b.LLMKeys()) != 2 {
		t.Errorf("keys: stt %v tts %v llm %v", b.STTKeys(), b.TTSKeys(), b.LLMKeys())
	}
}
