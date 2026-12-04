package speech

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testWAV() []byte {
	const n = 160
	pcm := make([]byte, 2*n)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(1000+i))
	}
	out := make([]byte, 44+len(pcm))
	copy(out, "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(36+len(pcm)))
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1)
	binary.LittleEndian.PutUint16(out[22:], 1)
	binary.LittleEndian.PutUint32(out[24:], 16000)
	binary.LittleEndian.PutUint32(out[28:], 32000)
	binary.LittleEndian.PutUint16(out[32:], 2)
	binary.LittleEndian.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(len(pcm)))
	copy(out[44:], pcm)
	return out
}

func withServer(t *testing.T, h http.HandlerFunc, f func(base string)) {
	t.Helper()
	s := httptest.NewServer(h)
	defer s.Close()
	old := HTTP
	HTTP = s.Client()
	defer func() { HTTP = old }()
	f(s.URL)
}

func TestOpenAITranscribe(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" {
			t.Errorf("path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test" {
			t.Errorf("authorization %q", got)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if got := r.FormValue("model"); got != "whisper-1" {
			t.Errorf("model %q", got)
		}
		if got := r.FormValue("language"); got != "vi" {
			t.Errorf("language %q", got)
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		if string(b[:4]) != "RIFF" {
			t.Errorf("not WAV: %q", b[:4])
		}
		fmt.Fprint(w, `{"text":"xin chào"}`)
	}, func(base string) {
		got, err := Transcribe(context.Background(), STT{
			Provider: OpenAI, Endpoint: base + "/v1", Key: "sk-test", Language: "vi-VN",
		}, []int16{1, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		if got != "xin chào" {
			t.Errorf("heard %q", got)
		}
	})
}

func TestOpenAISynthesize(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/speech" {
			t.Errorf("path %s", r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "tts-1" || body["voice"] != "alloy" || body["input"] != "hello" {
			t.Errorf("body %v", body)
		}
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write(testWAV())
	}, func(base string) {
		got, err := Synthesize(context.Background(), TTS{
			Provider: OpenAI, Endpoint: base + "/v1", Key: "sk-test",
		}, "hello")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 {
			t.Fatal("no samples")
		}
	})
}

func TestGoogleTranscribeAndSynthesize(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "g-key" {
			t.Errorf("key %q", r.URL.Query().Get("key"))
		}
		switch r.URL.Path {
		case "/v1/speech:recognize":
			var body struct {
				Config struct {
					LanguageCode string `json:"languageCode"`
				} `json:"config"`
				Audio struct {
					Content string `json:"content"`
				} `json:"audio"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Config.LanguageCode != "vi-VN" {
				t.Errorf("language %q", body.Config.LanguageCode)
			}
			if _, err := base64.StdEncoding.DecodeString(body.Audio.Content); err != nil {
				t.Errorf("audio %v", err)
			}
			fmt.Fprint(w, `{"results":[{"alternatives":[{"transcript":"chào bạn"}]}]}`)
		case "/v1/text:synthesize":
			out := map[string]string{"audioContent": base64.StdEncoding.EncodeToString(testWAV())}
			_ = json.NewEncoder(w).Encode(out)
		default:
			t.Errorf("path %s", r.URL.Path)
		}
	}, func(base string) {
		got, err := Transcribe(context.Background(), STT{
			Provider: Google, Endpoint: base, Key: "g-key", Language: "vi",
		}, []int16{1, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		if got != "chào bạn" {
			t.Errorf("heard %q", got)
		}
		voice, err := Synthesize(context.Background(), TTS{
			Provider: Google, Endpoint: base, Key: "g-key", Language: "vi",
		}, "hello")
		if err != nil {
			t.Fatal(err)
		}
		if len(voice) == 0 {
			t.Fatal("no samples")
		}
	})
}

func TestElevenLabsTranscribeAndSynthesize(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "el-key" {
			t.Errorf("key %q", r.Header.Get("xi-api-key"))
		}
		switch {
		case r.URL.Path == "/v1/speech-to-text":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatal(err)
			}
			if r.FormValue("model_id") != "scribe_v1" {
				t.Errorf("model %q", r.FormValue("model_id"))
			}
			fmt.Fprint(w, `{"text":"xin chào"}`)
		case strings.HasPrefix(r.URL.Path, "/v1/text-to-speech/"):
			if r.URL.Query().Get("output_format") != "pcm_16000" {
				t.Errorf("format %q", r.URL.Query().Get("output_format"))
			}
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["model_id"] != "eleven_multilingual_v2" || body["text"] != "hello" {
				t.Errorf("body %v", body)
			}
			w.Header().Set("Content-Type", "audio/pcm")
			for i := 0; i < 16; i++ {
				_ = binary.Write(w, binary.LittleEndian, int16(1000+i))
			}
		default:
			t.Errorf("path %s", r.URL.Path)
		}
	}, func(base string) {
		got, err := Transcribe(context.Background(), STT{
			Provider: ElevenLabs, Endpoint: base, Key: "el-key",
		}, []int16{1, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		if got != "xin chào" {
			t.Errorf("heard %q", got)
		}
		voice, err := Synthesize(context.Background(), TTS{
			Provider: ElevenLabs, Endpoint: base, Key: "el-key", Voice: "voice-1",
		}, "hello")
		if err != nil {
			t.Fatal(err)
		}
		if len(voice) != 16 || voice[0] != 1000 || voice[15] != 1015 {
			t.Errorf("samples %v", voice)
		}
	})
}

func TestSTTKeysAreTriedInOrder(t *testing.T) {
	var seen []string
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Authorization"))
		if len(seen) == 1 {
			http.Error(w, "quota", http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"text":"ok"}`)
	}, func(base string) {
		got, err := Transcribe(context.Background(), STT{
			Provider: OpenAI, Endpoint: base + "/v1", Keys: []string{"one", "two"},
		}, []int16{1, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		if got != "ok" || strings.Join(seen, ",") != "Bearer one,Bearer two" {
			t.Errorf("heard %q after %v", got, seen)
		}
	})
}

func TestTTSKeysAreTriedInOrder(t *testing.T) {
	var seen []string
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Authorization"))
		if len(seen) == 1 {
			http.Error(w, "quota", http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write(testWAV())
	}, func(base string) {
		got, err := Synthesize(context.Background(), TTS{
			Provider: OpenAI, Endpoint: base + "/v1", Keys: []string{"one", "two"},
		}, "hello")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 || strings.Join(seen, ",") != "Bearer one,Bearer two" {
			t.Errorf("no speech after %v", seen)
		}
	})
}
