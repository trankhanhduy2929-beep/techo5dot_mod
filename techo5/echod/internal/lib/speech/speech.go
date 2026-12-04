// Package speech talks to the speech-to-text and text-to-speech services a direct voice turn uses:
// Wyoming servers (faster-whisper, Piper), OpenAI's and Groq's audio APIs, Google Cloud Speech and
// Text-to-Speech, ElevenLabs, and any OpenAI-compatible endpoint of one's own.
//
// Audio goes in and comes out as 16 kHz mono 16-bit samples, which is what the device records and
// plays for a voice turn. The cloud services are asked for MP3 or raw PCM where they can give it, so
// the device needs no codec beyond what it already has for announcements.
package speech

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/feature/media"
	"github.com/HuskerMinion/techo5/echod/internal/lib/wyoming"
)

// Providers. An empty provider is Wyoming, as it was before the others existed.
const (
	Wyoming    = "wyoming"
	OpenAI     = "openai"
	Groq       = "groq"
	Google     = "google"
	ElevenLabs = "elevenlabs"
	Custom     = "custom"
)

// STT is one speech-to-text service.
type STT struct {
	Provider string
	Endpoint string   // Wyoming host:port, or the service's base address
	Key      string   // one key, kept for old callers
	Keys     []string // the keys in the order they are tried
	Model    string
	Language string
}

// TTS is one text-to-speech service.
type TTS struct {
	Provider string
	Endpoint string
	Key      string
	Keys     []string
	Model    string
	Voice    string
	Language string
}

// defaultElevenVoice is ElevenLabs' public Rachel voice, a multilingual one, so a key alone speaks.
const defaultElevenVoice = "21m00Tcm4TlvDq8ikWAM"

// HTTP is the client for the cloud services. A variable so tests can give it a server of their own.
var HTTP = &http.Client{Timeout: 90 * time.Second}

// maxBody bounds what one service may send back: a minute of speech is far under this.
const maxBody = 16 << 20

// Transcribe sends one utterance, 16 kHz mono 16-bit samples, and returns the words. A cloud service
// is tried with each key in turn when its answer says the key is out of quota, refused or rate
// limited, so a list of keys keeps the device answering after one runs out.
func Transcribe(ctx context.Context, c STT, pcm []int16) (string, error) {
	if len(pcm) == 0 {
		return "", errors.New("speech: no audio")
	}
	if provider(c.Provider) == Wyoming {
		if c.Endpoint == "" {
			return "", errors.New("speech: no Wyoming speech-to-text server")
		}
		t, err := wyoming.Transcribe(ctx, c.Endpoint, language(c.Language, "en"))
		if err != nil {
			return "", err
		}
		buf := make([]byte, 0, 3200)
		for i, s := range pcm {
			buf = append(buf, byte(s), byte(s>>8))
			if len(buf) == cap(buf) || i == len(pcm)-1 {
				if err := t.Audio(buf); err != nil {
					t.Close()
					return "", err
				}
				buf = buf[:0]
			}
		}
		return t.Finish()
	}

	var last error
	for _, key := range keyChoices(c.Keys, c.Key) {
		c.Key = key
		heard, err := transcribeOne(ctx, c, pcm)
		if err == nil {
			return heard, nil
		}
		last = err
		if ctx.Err() != nil || !retryable(err) {
			return "", err
		}
	}
	return "", last
}

func transcribeOne(ctx context.Context, c STT, pcm []int16) (string, error) {
	switch provider(c.Provider) {
	case OpenAI, Groq, Custom:
		return openAITranscribe(ctx, c, pcm)
	case Google:
		return googleTranscribe(ctx, c, pcm)
	case ElevenLabs:
		return elevenTranscribe(ctx, c, pcm)
	default:
		return "", fmt.Errorf("speech: unknown speech-to-text provider %q", c.Provider)
	}
}

// Synthesize turns text into 16 kHz mono 16-bit samples, trying each key of a cloud service in turn
// when one is out of quota, refused or rate limited.
func Synthesize(ctx context.Context, c TTS, text string) ([]int16, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("speech: nothing to say")
	}
	if provider(c.Provider) == Wyoming {
		if c.Endpoint == "" {
			return nil, errors.New("speech: no Wyoming text-to-speech server")
		}
		samples, f, err := wyoming.Synthesize(ctx, c.Endpoint, text, c.Voice)
		if err != nil {
			return nil, err
		}
		return media.ToVoiceRate(samples, f.Rate), nil
	}

	var last error
	for _, key := range keyChoices(c.Keys, c.Key) {
		c.Key = key
		voice, err := synthesizeOne(ctx, c, text)
		if err == nil {
			return voice, nil
		}
		last = err
		if ctx.Err() != nil || !retryable(err) {
			return nil, err
		}
	}
	return nil, last
}

func synthesizeOne(ctx context.Context, c TTS, text string) ([]int16, error) {
	switch provider(c.Provider) {
	case OpenAI, Groq, Custom:
		return openAISynthesize(ctx, c, text)
	case Google:
		return googleSynthesize(ctx, c, text)
	case ElevenLabs:
		return elevenSynthesize(ctx, c, text)
	default:
		return nil, fmt.Errorf("speech: unknown text-to-speech provider %q", c.Provider)
	}
}

// keyChoices is the keys one service is tried with: the ones passed, else the older single key, and
// one empty key for a custom endpoint that needs none.
func keyChoices(keys []string, key string) []string {
	var out []string
	seen := make(map[string]bool)
	add := func(k string) {
		k = strings.TrimSpace(k)
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for _, k := range keys {
		add(k)
	}
	if len(out) == 0 {
		add(key)
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

func provider(p string) string {
	if p == "" {
		return Wyoming
	}
	return p
}

// openAITranscribe is the /audio/transcriptions shape shared by OpenAI, Groq and OpenAI-compatible
// servers.
func openAITranscribe(ctx context.Context, c STT, pcm []int16) (string, error) {
	model := c.Model
	if model == "" {
		if provider(c.Provider) == Groq {
			model = "whisper-large-v3-turbo"
		} else {
			model = "whisper-1"
		}
	}
	if c.Key == "" && provider(c.Provider) != Custom {
		return "", fmt.Errorf("speech: %s needs an API key", provider(c.Provider))
	}
	ep := endpoint(c.Endpoint, "/audio/transcriptions")
	if ep == "" {
		return "", errors.New("speech: no speech-to-text endpoint")
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", err
	}
	if _, err := part.Write(wav(pcm)); err != nil {
		return "", err
	}
	_ = mw.WriteField("model", model)
	if l := shortLanguage(c.Language); l != "" {
		_ = mw.WriteField("language", l)
	}
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	bearer(req, c.Key)
	resp, err := send(req)
	if err != nil {
		return "", err
	}
	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return "", fmt.Errorf("speech: not a transcription: %w", err)
	}
	return strings.TrimSpace(out.Text), nil
}

// googleTranscribe is Google Cloud Speech-to-Text v1's speech:recognize.
func googleTranscribe(ctx context.Context, c STT, pcm []int16) (string, error) {
	if c.Key == "" && c.Endpoint == "" {
		return "", errors.New("speech: Google speech-to-text needs an API key")
	}
	ep := withQuery(endpoint(c.Endpoint, "/v1/speech:recognize"), "key", c.Key)
	if ep == "" {
		return "", errors.New("speech: no Google speech-to-text endpoint")
	}
	body := map[string]any{
		"config": map[string]any{
			"encoding":        "LINEAR16",
			"sampleRateHertz": 16000,
			"languageCode":    googleLanguage(c.Language),
		},
		"audio": map[string]string{"content": base64.StdEncoding.EncodeToString(pcmBytes(pcm))},
	}
	resp, err := postJSON(ctx, ep, body)
	if err != nil {
		return "", err
	}
	var out struct {
		Results []struct {
			Alternatives []struct {
				Transcript string `json:"transcript"`
			} `json:"alternatives"`
		} `json:"results"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return "", fmt.Errorf("speech: not a transcription: %w", err)
	}
	var words []string
	for _, r := range out.Results {
		for _, a := range r.Alternatives {
			if a.Transcript != "" {
				words = append(words, a.Transcript)
			}
		}
	}
	return strings.TrimSpace(strings.Join(words, " ")), nil
}

// elevenTranscribe is ElevenLabs' speech-to-text endpoint.
func elevenTranscribe(ctx context.Context, c STT, pcm []int16) (string, error) {
	if c.Key == "" {
		return "", errors.New("speech: ElevenLabs needs an API key")
	}
	ep := endpoint(c.Endpoint, "/v1/speech-to-text")
	if ep == "" {
		return "", errors.New("speech: no ElevenLabs speech-to-text endpoint")
	}
	model := c.Model
	if model == "" {
		model = "scribe_v1"
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", err
	}
	if _, err := part.Write(wav(pcm)); err != nil {
		return "", err
	}
	_ = mw.WriteField("model_id", model)
	if l := shortLanguage(c.Language); l != "" {
		_ = mw.WriteField("language_code", l)
	}
	if err := mw.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("xi-api-key", c.Key)
	resp, err := send(req)
	if err != nil {
		return "", err
	}
	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return "", fmt.Errorf("speech: not a transcription: %w", err)
	}
	return strings.TrimSpace(out.Text), nil
}

// openAISynthesize is the /audio/speech shape shared by OpenAI, Groq and OpenAI-compatible servers.
func openAISynthesize(ctx context.Context, c TTS, text string) ([]int16, error) {
	if c.Key == "" && provider(c.Provider) != Custom {
		return nil, fmt.Errorf("speech: %s needs an API key", provider(c.Provider))
	}
	ep := endpoint(c.Endpoint, "/audio/speech")
	if ep == "" {
		return nil, errors.New("speech: no text-to-speech endpoint")
	}
	model := c.Model
	voice := c.Voice
	switch provider(c.Provider) {
	case OpenAI:
		if model == "" {
			model = "tts-1"
		}
		if voice == "" {
			voice = "alloy"
		}
	case Groq:
		if model == "" {
			model = "playai-tts"
		}
		if voice == "" {
			voice = "Fritz-PlayAI"
		}
	case Custom:
		if model == "" {
			model = "tts-1"
		}
		if voice == "" {
			voice = "alloy"
		}
	}
	body := map[string]any{"model": model, "input": text, "response_format": "mp3"}
	if voice != "" {
		body["voice"] = voice
	}
	resp, contentType, err := postAudio(ctx, ep, body, c.Key)
	if err != nil {
		return nil, err
	}
	return media.DecodeVoice(resp, contentType, ep)
}

// googleSynthesize is Google Cloud Text-to-Speech v1's text:synthesize.
func googleSynthesize(ctx context.Context, c TTS, text string) ([]int16, error) {
	if c.Key == "" && c.Endpoint == "" {
		return nil, errors.New("speech: Google text-to-speech needs an API key")
	}
	ep := withQuery(endpoint(c.Endpoint, "/v1/text:synthesize"), "key", c.Key)
	if ep == "" {
		return nil, errors.New("speech: no Google text-to-speech endpoint")
	}
	lang := googleLanguage(c.Language)
	if c.Language == "" && c.Voice != "" {
		parts := strings.Split(c.Voice, "-")
		if len(parts) >= 2 {
			lang = parts[0] + "-" + parts[1]
		}
	}
	voice := map[string]any{"languageCode": lang}
	if c.Voice != "" {
		voice["name"] = c.Voice
	}
	body := map[string]any{
		"input":       map[string]string{"text": text},
		"voice":       voice,
		"audioConfig": map[string]string{"audioEncoding": "MP3"},
	}
	resp, err := postJSON(ctx, ep, body)
	if err != nil {
		return nil, err
	}
	var out struct {
		AudioContent string `json:"audioContent"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return nil, fmt.Errorf("speech: not speech: %w", err)
	}
	audio, err := base64.StdEncoding.DecodeString(out.AudioContent)
	if err != nil {
		return nil, fmt.Errorf("speech: Google's audio is not base64: %w", err)
	}
	if len(audio) == 0 {
		return nil, errors.New("speech: Google sent no audio")
	}
	return media.DecodeVoice(audio, "audio/mpeg", ep)
}

// elevenSynthesize is ElevenLabs' text-to-speech endpoint, asked for raw 16 kHz PCM.
func elevenSynthesize(ctx context.Context, c TTS, text string) ([]int16, error) {
	if c.Key == "" {
		return nil, errors.New("speech: ElevenLabs needs an API key")
	}
	voice := c.Voice
	if voice == "" {
		voice = defaultElevenVoice
	}
	ep := endpoint(c.Endpoint, "/v1/text-to-speech/"+url.PathEscape(voice))
	if ep == "" {
		return nil, errors.New("speech: no ElevenLabs text-to-speech endpoint")
	}
	ep = withQuery(ep, "output_format", "pcm_16000")
	model := c.Model
	if model == "" {
		model = "eleven_multilingual_v2"
	}
	body := map[string]any{"text": text, "model_id": model}
	req, err := jsonRequest(ctx, ep, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("xi-api-key", c.Key)
	req.Header.Set("Accept", "audio/pcm")
	resp, contentType, err := sendWithType(req)
	if err != nil {
		return nil, err
	}
	if strings.Contains(strings.ToLower(contentType), "json") {
		return nil, fmt.Errorf("speech: ElevenLabs answered an error: %.200s", strings.TrimSpace(string(resp)))
	}
	if strings.Contains(strings.ToLower(contentType), "mpeg") || startsAudioFile(resp) {
		return media.DecodeVoice(resp, contentType, ep)
	}
	return pcmSamples(resp)
}

// postJSON sends one JSON request.
func postJSON(ctx context.Context, ep string, body any) ([]byte, error) {
	req, err := jsonRequest(ctx, ep, body)
	if err != nil {
		return nil, err
	}
	return send(req)
}

// postAudio sends one JSON request and returns the audio body and its content type.
func postAudio(ctx context.Context, ep string, body any, key string) ([]byte, string, error) {
	req, err := jsonRequest(ctx, ep, body)
	if err != nil {
		return nil, "", err
	}
	bearer(req, key)
	return sendWithType(req)
}

func jsonRequest(ctx context.Context, ep string, body any) (*http.Request, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func bearer(req *http.Request, key string) {
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
}

func send(req *http.Request) ([]byte, error) {
	b, _, err := sendWithType(req)
	return b, err
}

// statusError is a service's refusal, kept with its status so the caller can tell a key that is out
// of quota or refused (and worth trying another key for) from a request that would fail for any key.
type statusError struct {
	Code   int
	Status string
	Body   string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("speech: %s: %.300s", e.Status, e.Body)
}

func retryable(err error) bool {
	var e *statusError
	if !errors.As(err, &e) {
		return false
	}
	switch e.Code {
	case http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusForbidden,
		http.StatusRequestTimeout, http.StatusTooManyRequests,
		http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func sendWithType(req *http.Request) ([]byte, string, error) {
	resp, err := HTTP.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("speech: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, "", fmt.Errorf("speech: reading the answer: %w", err)
	}
	if len(body) > maxBody {
		return nil, "", fmt.Errorf("speech: the answer is larger than %d bytes", maxBody)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", &statusError{Code: resp.StatusCode, Status: resp.Status, Body: strings.TrimSpace(string(body))}
	}
	return body, resp.Header.Get("Content-Type"), nil
}

// endpoint joins a base and the API path. A base that already names that path is used as it is, so
// a full endpoint typed on the setup page is not given the path twice.
func endpoint(base, path string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, path) {
		return base
	}
	if strings.HasSuffix(base, "/v1") && strings.HasPrefix(path, "/v1/") {
		return base + strings.TrimPrefix(path, "/v1")
	}
	return base + path
}

func withQuery(raw, key, value string) string {
	if value == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	return u.String()
}

func googleLanguage(l string) string {
	l = strings.TrimSpace(strings.ReplaceAll(l, "_", "-"))
	if l == "" {
		return "en-US"
	}
	if strings.Contains(l, "-") {
		return l
	}
	names := map[string]string{
		"ar": "ar-XA", "bn": "bn-IN", "cs": "cs-CZ", "da": "da-DK", "de": "de-DE",
		"el": "el-GR", "en": "en-US", "es": "es-ES", "fi": "fi-FI", "fr": "fr-FR",
		"he": "he-IL", "hi": "hi-IN", "hu": "hu-HU", "id": "id-ID", "it": "it-IT",
		"ja": "ja-JP", "ko": "ko-KR", "ms": "ms-MY", "nl": "nl-NL", "no": "nb-NO",
		"pl": "pl-PL", "pt": "pt-BR", "ro": "ro-RO", "ru": "ru-RU", "sk": "sk-SK",
		"sv": "sv-SE", "ta": "ta-IN", "th": "th-TH", "tr": "tr-TR", "uk": "uk-UA",
		"vi": "vi-VN", "zh": "zh-CN",
	}
	if v, ok := names[strings.ToLower(l)]; ok {
		return v
	}
	return "en-US"
}

func language(l, fallback string) string {
	if v := strings.TrimSpace(l); v != "" {
		return v
	}
	return fallback
}

func shortLanguage(l string) string {
	l = strings.TrimSpace(strings.ReplaceAll(l, "_", "-"))
	if l == "" {
		return ""
	}
	if i := strings.IndexByte(l, '-'); i >= 0 {
		return l[:i]
	}
	return l
}

func pcmBytes(pcm []int16) []byte {
	out := make([]byte, 2*len(pcm))
	for i, s := range pcm {
		binary.LittleEndian.PutUint16(out[2*i:], uint16(s))
	}
	return out
}

func pcmSamples(b []byte) ([]int16, error) {
	if len(b)%2 != 0 {
		return nil, fmt.Errorf("speech: %d bytes is not whole 16-bit samples", len(b))
	}
	out := make([]int16, len(b)/2)
	for i := range out {
		out[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return out, nil
}

func startsAudioFile(b []byte) bool {
	return len(b) >= 4 && (string(b[:4]) == "RIFF" || string(b[:3]) == "ID3" || (b[0] == 0xFF && b[1]&0xE0 == 0xE0))
}

// wav wraps the device's samples in the header the speech services take.
func wav(pcm []int16) []byte {
	data := pcmBytes(pcm)
	out := make([]byte, 44+len(data))
	copy(out, "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(36+len(data)))
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1)
	binary.LittleEndian.PutUint16(out[22:], 1)
	binary.LittleEndian.PutUint32(out[24:], 16000)
	binary.LittleEndian.PutUint32(out[28:], 32000)
	binary.LittleEndian.PutUint16(out[32:], 2)
	binary.LittleEndian.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(len(data)))
	copy(out[44:], data)
	return out
}
