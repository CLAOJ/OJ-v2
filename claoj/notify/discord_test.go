package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/config"
)

type recordedRequest struct {
	method      string
	contentType string
	body        []byte
}

func newRecorder(t *testing.T, status int) (*httptest.Server, *[]recordedRequest) {
	t.Helper()
	var got []recordedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Logf("read body: %v", err)
		}
		got = append(got, recordedRequest{
			method:      r.Method,
			contentType: r.Header.Get("Content-Type"),
			body:        body,
		})
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func decodePayload(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode payload %q: %v", string(body), err)
	}
	return payload
}

func firstEmbed(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	embeds, ok := payload["embeds"].([]any)
	if !ok || len(embeds) != 1 {
		t.Fatalf("expected exactly one embed, got %#v", payload["embeds"])
	}
	embed, ok := embeds[0].(map[string]any)
	if !ok {
		t.Fatalf("embed is not an object: %#v", embeds[0])
	}
	return embed
}

func TestPostTicketPayload(t *testing.T) {
	srv, got := newRecorder(t, http.StatusNoContent)

	site := "https://claoj.example"
	ev := TicketEvent{
		Kind:     "new",
		TicketID: 42,
		Title:    "Judge says WA but I think AC",
		Author:   "alice",
		Body:     "My code prints the right answer.",
	}
	if err := postTicket(context.Background(), srv.URL, site, ev); err != nil {
		t.Fatalf("postTicket: %v", err)
	}

	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	req := (*got)[0]
	if req.method != http.MethodPost {
		t.Errorf("method = %q, want POST", req.method)
	}
	if !strings.HasPrefix(req.contentType, "application/json") {
		t.Errorf("content-type = %q, want application/json", req.contentType)
	}

	payload := decodePayload(t, req.body)
	embed := firstEmbed(t, payload)

	if want := site + "/admin/tickets/42"; embed["url"] != want {
		t.Errorf("embed url = %v, want %s", embed["url"], want)
	}
	title, _ := embed["title"].(string)
	if !strings.Contains(title, "#42") {
		t.Errorf("title = %q, want it to contain #42", title)
	}
	if !strings.Contains(title, ev.Title) {
		t.Errorf("title = %q, want it to contain %q", title, ev.Title)
	}

	author, _ := embed["author"].(map[string]any)
	if author["name"] != "alice" {
		t.Errorf("author.name = %v, want alice", author["name"])
	}
	if embed["description"] != ev.Body {
		t.Errorf("description = %v, want %q", embed["description"], ev.Body)
	}
	if embed["color"] != float64(0x5865F2) {
		t.Errorf("color = %v, want %d", embed["color"], 0x5865F2)
	}

	mentions, ok := payload["allowed_mentions"].(map[string]any)
	if !ok {
		t.Fatalf("allowed_mentions missing or not an object: %#v", payload["allowed_mentions"])
	}
	parse, ok := mentions["parse"].([]any)
	if !ok {
		t.Fatalf("allowed_mentions.parse is not an array: %#v", mentions["parse"])
	}
	if len(parse) != 0 {
		t.Errorf("allowed_mentions.parse = %#v, want empty array", parse)
	}
}

func TestPostTicketReplyColor(t *testing.T) {
	srv, got := newRecorder(t, http.StatusNoContent)

	ev := TicketEvent{Kind: "reply", TicketID: 7, Title: "Broken statement", Author: "bob", Body: "ping"}
	if err := postTicket(context.Background(), srv.URL, "https://claoj.example", ev); err != nil {
		t.Fatalf("postTicket: %v", err)
	}

	embed := firstEmbed(t, decodePayload(t, (*got)[0].body))
	if embed["color"] != float64(0x57F287) {
		t.Errorf("color = %v, want %d", embed["color"], 0x57F287)
	}
	title, _ := embed["title"].(string)
	if !strings.Contains(title, "#7") {
		t.Errorf("title = %q, want it to contain #7", title)
	}
}

func TestPostTicketTruncates(t *testing.T) {
	srv, got := newRecorder(t, http.StatusNoContent)

	ev := TicketEvent{
		Kind:     "new",
		TicketID: 1,
		Title:    strings.Repeat("t", 300),
		Author:   "carol",
		Body:     strings.Repeat("b", 5000),
	}
	if err := postTicket(context.Background(), srv.URL, "https://claoj.example", ev); err != nil {
		t.Fatalf("postTicket: %v", err)
	}

	embed := firstEmbed(t, decodePayload(t, (*got)[0].body))

	title, _ := embed["title"].(string)
	if n := utf8.RuneCountInString(title); n > 256 {
		t.Errorf("title length = %d, want <= 256", n)
	}
	if !strings.Contains(title, "#1") {
		t.Errorf("title = %q, want it to contain #1", title)
	}

	description, _ := embed["description"].(string)
	if n := utf8.RuneCountInString(description); n > 1001 {
		t.Errorf("description length = %d, want <= 1001", n)
	}
	if !strings.HasSuffix(description, "…") {
		t.Errorf("description should end with an ellipsis, got %q", tail(description, 20))
	}
}

func tail(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

func TestNotifyTicketNoURL(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	prevWebhook, prevSite := config.C.Notify.DiscordTicketWebhook, config.C.App.SiteFullURL
	defer func() {
		config.C.Notify.DiscordTicketWebhook = prevWebhook
		config.C.App.SiteFullURL = prevSite
	}()

	config.C.App.SiteFullURL = "https://claoj.example"
	config.C.Notify.DiscordTicketWebhook = ""
	NotifyTicket(TicketEvent{Kind: "new", TicketID: 3, Title: "x", Author: "dave", Body: "y"})

	// Sanity check: the same server does get hit when the URL is configured, so
	// the count below really means "not called".
	config.C.Notify.DiscordTicketWebhook = srv.URL
	NotifyTicket(TicketEvent{Kind: "new", TicketID: 3, Title: "x", Author: "dave", Body: "y"})
	deadline := time.Now().Add(2 * time.Second)
	for atomic.LoadInt64(&hits) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if atomic.LoadInt64(&hits) != 1 {
		t.Fatalf("expected 1 request with a configured URL, got %d", atomic.LoadInt64(&hits))
	}

	config.C.Notify.DiscordTicketWebhook = ""
	NotifyTicket(TicketEvent{Kind: "new", TicketID: 3, Title: "x", Author: "dave", Body: "y"})
	time.Sleep(100 * time.Millisecond)
	if n := atomic.LoadInt64(&hits); n != 1 {
		t.Errorf("expected no request with an empty URL, hit count = %d", n)
	}
}

func TestPostTicketTrimsSiteTrailingSlash(t *testing.T) {
	srv, got := newRecorder(t, http.StatusNoContent)

	if err := postTicket(context.Background(), srv.URL, "https://claoj.example/",
		TicketEvent{Kind: "new", TicketID: 5, Title: "t", Author: "frank", Body: "b"}); err != nil {
		t.Fatalf("postTicket: %v", err)
	}

	embed := firstEmbed(t, decodePayload(t, (*got)[0].body))
	if want := "https://claoj.example/admin/tickets/5"; embed["url"] != want {
		t.Errorf("embed url = %v, want %s", embed["url"], want)
	}
}

// The webhook URL's path carries the token, so a Go *url.Error (whose message
// embeds the full URL) must never reach the logs.
func TestPostTicketErrorHidesURL(t *testing.T) {
	const secret = "SECRETTOKEN"
	webhook := "http://127.0.0.1:1/api/webhooks/123/" + secret

	err := postTicket(context.Background(), webhook, "https://claoj.example",
		TicketEvent{Kind: "new", TicketID: 11, Title: "t", Author: "gina", Body: "b"})
	if err == nil {
		t.Fatal("expected an error for an unreachable host, got nil")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("error leaks the token: %q", err.Error())
	}
	if strings.Contains(err.Error(), webhook) {
		t.Errorf("error leaks the webhook URL: %q", err.Error())
	}
	if err.Error() == "" {
		t.Error("error message is empty")
	}
}

func TestPostTicketServerError(t *testing.T) {
	srv, _ := newRecorder(t, http.StatusInternalServerError)

	err := postTicket(context.Background(), srv.URL, "https://claoj.example",
		TicketEvent{Kind: "new", TicketID: 9, Title: "t", Author: "erin", Body: "b"})
	if err == nil {
		t.Fatal("expected an error for a 500 response, got nil")
	}
}

func TestPostNotice(t *testing.T) {
	srv, got := newRecorder(t, http.StatusNoContent)
	old := config.C
	t.Cleanup(func() { config.C = old })
	config.C.Notify.DiscordTicketWebhook = ""
	if err := PostNotice("x", "https://claoj.example", nil); err != nil {
		t.Fatalf("without a webhook: %v", err)
	}
	config.C.Notify.DiscordTicketWebhook = srv.URL
	if err := PostNotice("Mới: @everyone [x](https://evil.example)", "https://claoj.example/admin", []string{"**a** - ann"}); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*got))
	}
	payload := decodePayload(t, (*got)[0].body)
	embed := firstEmbed(t, payload)
	if title, _ := embed["title"].(string); strings.Contains(title, "[x](") {
		t.Errorf("title %q holds a link of the user", title)
	}
	if embed["description"] != `\*\*a\*\* - ann` {
		t.Errorf("description = %q", embed["description"])
	}
	if _, has := embed["author"]; has {
		t.Error("an empty author is not sent")
	}
}
