package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpointAddsV1ToABareServer(t *testing.T) {
	for base, want := range map[string]string{
		"http://192.168.1.20:8080":       "http://192.168.1.20:8080/v1/chat/completions",
		"http://192.168.1.20:8080/":      "http://192.168.1.20:8080/v1/chat/completions",
		"http://192.168.1.20:8080/v1":    "http://192.168.1.20:8080/v1/chat/completions",
		"https://example.com/openai/v1/": "https://example.com/openai/v1/chat/completions",
	} {
		if got := endpoint(base); got != want {
			t.Errorf("endpoint(%q) = %q, want %q", base, got, want)
		}
	}
}

// A key out of quota is followed by the next one; the answer comes from the second.
func TestAKeyOutOfQuotaIsTriedWithTheNext(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Authorization"))
		if len(seen) == 1 {
			http.Error(w, "quota", http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	c := &Client{Base: srv.URL + "/v1", Keys: []string{"one", "two"}}
	m, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil || m.Content != "ok" {
		t.Fatalf("%v %q", err, m.Content)
	}
	if got := strings.Join(seen, ","); got != "Bearer one,Bearer two" {
		t.Errorf("keys seen %q", got)
	}
}
