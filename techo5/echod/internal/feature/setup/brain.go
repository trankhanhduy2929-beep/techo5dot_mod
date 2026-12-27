package setup

import (
	"fmt"
	"html"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/voice"
	"github.com/HuskerMinion/techo5/echod/internal/feature/wakeword"
)

// listeningSection is how long the device listens again after an answer, and how many times in a row:
// Home Assistant's two settings for the first wake word, here for a device that has none.
func listeningSection(w http.ResponseWriter, token string) {
	sectionOpen(w, "listening", "Listening after an answer",
		listeningSummary(int(wakeword.FollowUp(0).Seconds()), wakeword.FollowUps(0))...)
	fmt.Fprint(w, `<form method="post" action="/setup/save">`)
	hidden(w, token, "listening")
	fmt.Fprintf(w, `<label for="fu">Keep listening for (seconds, 0 for only when asked a question)</label>
	 <input id="fu" name="followup" type="number" min="0" max="30" value="%d">
	 <label for="fus">Times in a row (0 for no limit)</label>
	 <input id="fus" name="followups" type="number" min="0" max="10" value="%d">
	 <p class="note">After an answer the device listens again without the wake word, for this long and this
	  many times. A question the assistant asks is always listened for.</p>
	 <p><button type="submit">Save</button></p></form>`,
		int(wakeword.FollowUp(0).Seconds()), wakeword.FollowUps(0))
	sectionClose(w)
}

// listeningSummary is the line on the shut card: how long it listens again and how many times, or that
// it listens again only after a question.
func listeningSummary(seconds, times int) []string {
	if seconds <= 0 {
		return []string{"Only after a question"}
	}
	out := []string{"On", fmt.Sprintf("%d s", seconds)}
	if times > 0 {
		out = append(out, fmt.Sprintf("%d %s in a row", times, plural(times, "time", "times")))
	}
	return out
}

func saveListening(r *http.Request) string {
	fu, err1 := strconv.Atoi(strings.TrimSpace(r.PostFormValue("followup")))
	fus, err2 := strconv.Atoi(strings.TrimSpace(r.PostFormValue("followups")))
	if err1 != nil || err2 != nil || fu < 0 || fu > 30 || fus < 0 || fus > 10 {
		return "listening is 0 to 30 seconds, and 0 to 10 times in a row"
	}
	wakeword.Get().SetFollowUp(0, fu)
	wakeword.Get().SetFollowUps(0, fus)
	return ""
}

// brainSection is where the voice answers come from: Home Assistant's Assist pipeline, or speech and a
// chat model reached directly (config.Brain). The key is never shown: it is written, or left alone.
//
// The servers, the model and its key are only for answering directly, and the page leaves them out
// while Home Assistant is chosen (.directonly, tabs.go). The search server, the page reader, the news
// and what the assistant should know stay: realtime voice uses them whichever is chosen here.
func brainSection(w http.ResponseWriter, token string) {
	b := config.Get().Brain
	sectionOpen(w, "brain", "Voice assistant", brainSummary(b)...)
	fmt.Fprint(w, `<form method="post" action="/setup/save">`)
	hidden(w, token, "brain")
	fmt.Fprintf(w, `<label for="mode">Answered by</label>
	 <select id="mode" name="mode">
	  <option value=""%s>Home Assistant (its Assist pipeline)</option>
	  <option value="direct"%s>Speech and a chat model, directly</option>
	 </select>
	 <p class="note">Directly, the device needs no Home Assistant: what is said goes to a speech-to-text
	  service, the words to a chat model that can set timers and alarms, play the radio and call other
	  devices, and the answer to a text-to-speech service. Wyoming servers (faster-whisper, Piper) are
	  the local choice; OpenAI, Groq, Google, ElevenLabs and any OpenAI-compatible endpoint are asked
	  over the network with the key below.</p>
	 <div class="directonly">
	 <h3>Speech to text</h3>
	 <label for="sttprovider">Provider</label>
	 <select id="sttprovider" name="sttprovider">%s</select>
	 <label for="stt">Endpoint</label>
	 <input id="stt" name="stt" value="%s" placeholder="%s" autocomplete="off">
	 <p class="note">Wyoming takes host:port; cloud providers take a base URL, empty for the service's own.</p>
	 <label for="sttmodel">Model (empty = auto)</label>
	 <input id="sttmodel" name="sttmodel" value="%s" placeholder="%s" autocomplete="off">
	 <p class="note">Để trống: OpenAI whisper-1, Groq whisper-large-v3-turbo, ElevenLabs scribe_v1.</p>
	 <label for="language">Language</label>
	 <input id="language" name="language" value="%s" placeholder="vi" maxlength="16" autocomplete="off">
	 %s
	 <h3>Text to speech</h3>
	 <label for="ttsprovider">Provider</label>
	 <select id="ttsprovider" name="ttsprovider">%s</select>
	 <label for="tts">Endpoint</label>
	 <input id="tts" name="tts" value="%s" placeholder="%s" autocomplete="off">
	 <p class="note">Wyoming takes host:port; cloud providers take a base URL, empty for the service's own.</p>
	 <label for="ttsmodel">Model (empty = auto)</label>
	 <input id="ttsmodel" name="ttsmodel" value="%s" placeholder="%s" autocomplete="off">
	 <p class="note">Để trống: OpenAI tts-1, Groq playai-tts, ElevenLabs eleven_multilingual_v2.</p>
	 <label for="voice">Voice (empty = auto)</label>
	 <input id="voice" name="voice" value="%s" placeholder="%s" list="tvoices" autocomplete="off">%s
	 <p class="note">Choose a voice from the list, or type the provider's own name.</p>
	 <p class="note">Empty chooses the service's own: OpenAI alloy, ElevenLabs Rachel, Piper and Google
	  their server/default. Dán nhiều key vào ô trên, mỗi dòng một key; loa tự thử key kế tiếp khi key
	  trước hết hạn mức, bị từ chối hoặc bị giới hạn tốc độ.</p>
	 %s
	 <h3>Chat model</h3>
	 <label for="llmprovider">Provider</label>
	 <select id="llmprovider" name="llmprovider">%s</select>
	 <label for="llm">Endpoint</label>
	 <input id="llm" name="llm" value="%s" placeholder="%s" autocomplete="off">
	 <p class="note">Empty uses the provider's own address. A full OpenAI-compatible endpoint, like
	  http://192.168.1.20:8080/v1, is used as typed.</p>
	 <label for="model">Model (empty = auto)</label>
	 <input id="model" name="model" value="%s" placeholder="only if the server has several" autocomplete="off">
	 %s
	 </div>
	 <label for="search">Web search (a SearXNG server)</label>
	 <input id="search" name="search" type="url" inputmode="url" value="%s" placeholder="http://192.168.1.20:8888" autocomplete="off">
	 <p class="note">To look up what the chat model cannot know: games, news, opening hours. SearXNG needs
	  its JSON format turned on (search.formats in its settings.yml). Empty: no looking things up.</p>
	 <label for="reader">Page reader</label>
	 <input id="reader" name="reader" type="url" inputmode="url" value="%s" placeholder="http://192.168.1.20:8891" autocomplete="off">
	 <p class="note">Optional: a browser that reads pages that fill themselves in with scripts, like a
	  store's hours (Dcore's tools/page-reader). Used only when a page has almost no text as it comes,
	  or the site turns the device away with an error.</p>
	 <label for="news">News updates</label>
	 <textarea id="news" name="news" rows="3" maxlength="2000" placeholder="City Radio https://example.com/news.xml">%s</textarea>
	 <p class="note">Asked for the news, the assistant plays the newest episode of a news podcast. ABC News
	  Update, Fox News Hourly Update and NPR News Now are built in. Add others here, one a line: a name,
	  then the podcast's feed address. The first one here plays when no source is named; with none here,
	  the assistant asks which.</p>
	 <label for="prompt">Anything the assistant should know</label>
	 <textarea id="prompt" name="prompt" rows="3" maxlength="2000">%s</textarea>
	 <p><button type="submit">Save</button></p></form>`,
		selected(b.Mode == config.BrainHomeAssistant), selected(b.Mode == config.BrainDirect),
		brainProviderOptions(b.STTProviderName(), config.STTProviders),
		html.EscapeString(b.STT), html.EscapeString(brainPlaceholder(b.STTProviderName(), "stt")),
		html.EscapeString(b.STTModel), html.EscapeString(brainModelPlaceholder(b.STTProviderName(), "stt")),
		html.EscapeString(b.Language), secretListField("sttkey", "API keys (one per line)", "sttkey", b.STTKey != "", "nosttkey"),
		brainProviderOptions(b.TTSProviderName(), config.TTSProviders),
		html.EscapeString(b.TTS), html.EscapeString(brainPlaceholder(b.TTSProviderName(), "tts")),
		html.EscapeString(b.TTSModel), html.EscapeString(brainModelPlaceholder(b.TTSProviderName(), "tts")),
		html.EscapeString(b.Voice), html.EscapeString(brainVoicePlaceholder(b.TTSProviderName())),
		brainVoiceList(b.TTSProviderName()),
		secretListField("ttskey", "API keys (one per line)", "ttskey", b.TTSKey != "", "nottskey"),
		brainProviderOptions(b.LLMProviderName(), config.LLMProviders),
		html.EscapeString(b.LLM), html.EscapeString(brainPlaceholder(b.LLMProviderName(), "llm")),
		html.EscapeString(b.Model), secretListField("key", "API keys (one per line)", "key", b.Key != "", "nokey"),
		html.EscapeString(b.Search), html.EscapeString(b.Reader), html.EscapeString(b.News), html.EscapeString(b.Prompt))
	sectionClose(w)
}

// brainProviderOptions draws the choices of one direct service. The empty value is not among them:
// the device's own default is the first choice, and a saved setting names it as it is.
func brainProviderOptions(current string, providers []string) string {
	var out strings.Builder
	for _, p := range providers {
		fmt.Fprintf(&out, `<option value="%s"%s>%s</option>`, html.EscapeString(p), selected(current == p),
			html.EscapeString(brainProviderLabel(p)))
	}
	return out.String()
}

func brainProviderLabel(p string) string {
	switch p {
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
	return p
}

func brainPlaceholder(provider, kind string) string {
	if kind == "llm" {
		switch provider {
		case "openai":
			return "https://api.openai.com/v1"
		case "groq":
			return "https://api.groq.com/openai/v1"
		case "google":
			return "https://generativelanguage.googleapis.com/v1beta/openai"
		}
		return "http://192.168.1.20:8080/v1"
	}
	switch provider {
	case "wyoming":
		if kind == "stt" {
			return "192.168.1.20:10300"
		}
		return "192.168.1.20:10200"
	case "openai":
		return "https://api.openai.com/v1"
	case "groq":
		return "https://api.groq.com/openai/v1"
	case "google":
		if kind == "stt" {
			return "https://speech.googleapis.com"
		}
		return "https://texttospeech.googleapis.com"
	case "elevenlabs":
		return "https://api.elevenlabs.io"
	}
	return "https://your-server.example/v1"
}

func brainModelPlaceholder(provider, kind string) string {
	if kind == "stt" {
		switch provider {
		case "openai":
			return "whisper-1"
		case "groq":
			return "whisper-large-v3-turbo"
		case "elevenlabs":
			return "scribe_v1"
		}
		return "whisper-1"
	}
	switch provider {
	case "openai":
		return "tts-1"
	case "groq":
		return "playai-tts"
	case "elevenlabs":
		return "eleven_multilingual_v2"
	}
	return "tts-1"
}

func brainVoicePlaceholder(provider string) string {
	switch provider {
	case "wyoming":
		return "en_US-lessac-medium"
	case "openai":
		return "alloy"
	case "google":
		return "vi-VN-Standard-A"
	case "elevenlabs":
		return "voice id (empty = Rachel)"
	}
	return "alloy"
}

// brainVoiceNames are the voices suggested for a cloud provider's text-to-speech field. The field
// still takes any voice name or id the provider has; Wyoming's installed voices and ElevenLabs'
// voice ids are the user's own.
func brainVoiceNames(provider string) []string {
	switch provider {
	case "openai":
		return []string{"alloy", "ash", "ballad", "coral", "echo", "fable", "nova", "onyx", "sage", "shimmer", "verse"}
	case "google":
		return []string{"vi-VN-Standard-A", "vi-VN-Standard-B", "vi-VN-Standard-C", "vi-VN-Standard-D",
			"vi-VN-Neural2-A", "vi-VN-Neural2-D", "en-US-Neural2-F", "en-US-Neural2-M"}
	}
	return nil
}

// brainVoiceList is the suggestion list for the text-to-speech voice field.
func brainVoiceList(provider string) string {
	var b strings.Builder
	b.WriteString(`<datalist id="tvoices">`)
	for _, v := range brainVoiceNames(provider) {
		fmt.Fprintf(&b, `<option value="%s"></option>`, html.EscapeString(v))
	}
	b.WriteString(`</datalist>`)
	return b.String()
}

// brainSummary is the line on the shut card: what answers, the model when it is answered directly and
// one is named, and whether it can search the web. The key is never said.
func brainSummary(b config.Brain) []string {
	var out []string
	if b.Mode == config.BrainDirect {
		out = append(out, "Directly")
		if b.Model != "" {
			out = append(out, b.Model)
		}
	} else {
		out = append(out, "Home Assistant")
	}
	if b.Search != "" {
		out = append(out, "web search on")
	}
	return out
}

// saveBrain keeps the form, refusing what could not work rather than keeping it to fail at the next
// wake word.
func saveBrain(r *http.Request) string {
	v := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	b := config.Brain{
		Mode:        config.BrainMode(v("mode")),
		STTProvider: v("sttprovider"),
		STT:         strings.TrimRight(v("stt"), "/"),
		STTModel:    v("sttmodel"),
		TTSProvider: v("ttsprovider"),
		TTS:         strings.TrimRight(v("tts"), "/"),
		TTSModel:    v("ttsmodel"),
		Voice:       v("voice"),
		Language:    v("language"),
		LLMProvider: v("llmprovider"),
		LLM:         strings.TrimRight(v("llm"), "/"),
		Model:       v("model"),
		Search:      strings.TrimRight(v("search"), "/"),
		Reader:      strings.TrimRight(v("reader"), "/"),
		News:        strings.TrimSpace(strings.ReplaceAll(r.PostFormValue("news"), "\r", "")),
		Prompt:      strings.TrimSpace(r.PostFormValue("prompt")),
	}
	if b.Mode != config.BrainHomeAssistant && b.Mode != config.BrainDirect {
		return "that is not a way of answering this device knows"
	}
	for _, p := range []struct {
		what, provider string
		providers      []string
	}{{"speech to text", b.STTProvider, config.STTProviders}, {"text to speech", b.TTSProvider, config.TTSProviders}, {"chat model", b.LLMProvider, config.LLMProviders}} {
		if p.provider != "" && !slices.Contains(p.providers, p.provider) {
			return p.what + " has a provider this device does not know"
		}
	}

	existed := config.Get().Brain
	sameSTT := existed.STTProviderName() == b.STTProviderName() && existed.STTServer() == b.STTServer()
	sameTTS := existed.TTSProviderName() == b.TTSProviderName() && existed.TTSServer() == b.TTSServer()
	sameLLM := existed.LLMProviderName() == b.LLMProviderName() && existed.LLMServer() == b.LLMServer()
	sttInput := cleanKeys(r.PostFormValue("sttkey"))
	ttsInput := cleanKeys(r.PostFormValue("ttskey"))
	llmInput := cleanKeys(r.PostFormValue("key"))
	sttKey := r.PostFormValue("nosttkey") != "yes" && sttInput == "" && sameSTT
	ttsKey := r.PostFormValue("nottskey") != "yes" && ttsInput == "" && sameTTS
	llmKey := r.PostFormValue("nokey") != "yes" && llmInput == "" && sameLLM

	if b.Mode == config.BrainDirect || b.STT != "" {
		if problem := checkSpeechEndpoint("speech to text", b.STTProviderName(), b.STT); problem != "" {
			return problem
		}
	}
	if b.Mode == config.BrainDirect || b.TTS != "" {
		if problem := checkSpeechEndpoint("text to speech", b.TTSProviderName(), b.TTS); problem != "" {
			return problem
		}
	}
	if b.Mode == config.BrainDirect && b.LLMProviderName() == "custom" && b.LLM == "" {
		return "a custom chat model needs an endpoint, like http://192.168.1.20:8080/v1"
	}
	if b.LLM != "" && !validHTTPAddr(b.LLM) {
		return "the chat model endpoint should be an address like http://192.168.1.20:8080/v1"
	}

	if b.Search != "" && !validHTTPAddr(b.Search) {
		return "the search server should be an address like http://192.168.1.20:8888"
	}
	if b.Reader != "" && !validHTTPAddr(b.Reader) {
		return "the page reader should be an address like http://192.168.1.20:8891"
	}
	if _, err := b.NewsSources(); err != nil {
		return "news updates: " + err.Error()
	}
	if b.Mode == config.BrainDirect {
		switch b.STTProviderName() {
		case "wyoming", "custom":
			if b.STT == "" {
				return "answering directly needs a speech-to-text endpoint"
			}
		default:
			if !sttKey && sttInput == "" {
				return "speech to text: " + b.STTProviderName() + " needs an API key"
			}
		}
		switch b.TTSProviderName() {
		case "wyoming", "custom":
			if b.TTS == "" {
				return "answering directly needs a text-to-speech endpoint"
			}
		default:
			if !ttsKey && ttsInput == "" {
				return "text to speech: " + b.TTSProviderName() + " needs an API key"
			}
		}
		if b.LLMProviderName() == "custom" {
			// Checked above.
		} else if !llmKey && llmInput == "" {
			return "the chat model: " + b.LLMProviderName() + " needs an API key"
		}
	}
	if strings.ContainsAny(b.Voice+b.Language+b.Model+b.STTModel+b.TTSModel, "\r\n") {
		return "the voice, language and models are one line each"
	}
	if err := config.Set().Brain().Set(b); err != nil {
		return "could not save it: " + err.Error()
	}
	for _, k := range []struct {
		name, what string
		save       func(string) error
	}{
		{"sttkey", "speech-to-text", config.Set().Brain().SetSTTKey},
		{"ttskey", "text-to-speech", config.Set().Brain().SetTTSKey},
		{"key", "chat model", config.Set().Brain().SetKey},
	} {
		switch key := r.PostFormValue(k.name); {
		case r.PostFormValue("no"+k.name) == "yes" || (k.name == "key" && r.PostFormValue("nokey") == "yes"):
			if err := k.save(""); err != nil {
				return "could not remove the " + k.what + " key: " + err.Error()
			}
		case key != "":
			if err := k.save(cleanKeys(key)); err != nil {
				return "could not save the " + k.what + " key: " + err.Error()
			}
		}
	}
	voice.RefreshSettings()
	slog.Info("setup page: the voice assistant was set", "mode", b.Mode,
		"stt", b.STTProviderName(), "tts", b.TTSProviderName(), "llm", b.LLMProviderName())
	return ""
}

func checkSpeechEndpoint(what, provider, endpoint string) string {
	switch provider {
	case "wyoming":
		if endpoint == "" {
			return what + " should be host:port, like 192.168.1.20:10300"
		}
		if _, port, err := net.SplitHostPort(endpoint); err != nil || port == "" {
			return what + " should be host:port, like 192.168.1.20:10300"
		}
	case "custom":
		if endpoint == "" {
			return what + " needs a custom endpoint"
		}
		if !validHTTPAddr(endpoint) {
			return what + " should be an address like https://server.example/v1"
		}
	default:
		if endpoint != "" && !validHTTPAddr(endpoint) {
			return what + " should be an address like https://api.example.com/v1"
		}
	}
	return ""
}

func cleanKeys(s string) string {
	return strings.Join(config.KeyList(s), "\n")
}

func validHTTPAddr(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
