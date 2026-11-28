package events

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/config"
)

// A foreign site must not open the event stream with the visitor's cookies
// (audit finding events/client.go:CheckOrigin:cross-site-subscription).
func TestCheckOrigin_OnlySiteOrigin(t *testing.T) {
	old := config.C.App.SiteFullURL
	t.Cleanup(func() { config.C.App.SiteFullURL = old })
	config.C.App.SiteFullURL = "https://oj.example.com/"
	for origin, want := range map[string]bool{
		"":                        true, // non-browser client: no ambient cookies to ride
		"https://oj.example.com":  true,
		"https://evil.example":    false,
		"http://oj.example.com":   false,
		"https://oj.example.com.": false,
	} {
		r := httptest.NewRequest("GET", "/api/events", nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if got := upgrader.CheckOrigin(r); got != want {
			t.Errorf("origin %q: got %v want %v", origin, got, want)
		}
	}
}

// One connection may not grow the hub's channel map without bound
// (audit finding events/hub:unbounded-channel-cardinality).
func TestSubscriptionLimits(t *testing.T) {
	if canSubscribe(nil, "sub_junk") || canSubscribe(nil, "sub_"+strings.Repeat("g", 32)) {
		t.Fatal("malformed sub_ channel accepted")
	}
	if !canSubscribe(nil, "sub_"+strings.Repeat("a1", 16)) {
		t.Fatal("well-formed sub_ channel refused")
	}
	c := &Client{}
	for i := 0; i < maxSubscriptions; i++ {
		if !c.takeSlot(strings.Repeat("x", i+1)) {
			t.Fatalf("slot %d refused", i)
		}
	}
	if c.takeSlot("one-more") {
		t.Fatal("subscription cap not enforced")
	}
	if !c.takeSlot("x") {
		t.Fatal("re-subscribing an existing channel must not count again")
	}
}
