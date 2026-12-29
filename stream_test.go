package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type mockTwitch func(*http.Request) (*http.Response, error)

func (f mockTwitch) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestTitle(t *testing.T) {
	c := Config{TID: "public", TToken: "example", StreamNote: "never transmit"}
	old := client.Transport
	defer func() { client.Transport = old }()
	calls := 0
	client.Transport = mockTwitch(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("Authorization") != "Bearer example" || r.Header.Get("Client-Id") != "public" {
			t.Fatal("headers")
		}
		status := 200
		var response string
		switch r.Method + " " + r.URL.String() {
		case "GET " + helix + "users":
			response = `{"data":[{"id":"17","login":"demo"}]}`
		case "GET " + helix + "channels?broadcaster_id=17":
			response = `{"data":[{"title":"Old"}]}`
		case "PATCH " + helix + "channels?broadcaster_id=17":
			b, _ := io.ReadAll(r.Body)
			if string(b) != `{"title":"Клатч 🎮"}` {
				t.Fatal(string(b))
			}
			status = 204
		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	ctx := context.Background()
	if twitchTitle(ctx, c, nil)["title"] != "Old" {
		t.Fatal("read")
	}
	if twitchTitle(ctx, c, &TitleEdit{"17", "Клатч 🎮"})["title"] != "Клатч 🎮" {
		t.Fatal("edit")
	}
	if twitchTitle(ctx, c, &TitleEdit{"17", strings.Repeat("я", 141)})["error"] == nil || calls != 3 {
		t.Fatal("validation")
	}
}
