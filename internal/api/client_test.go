package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCreateLinkUsesKuttAPIAndAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/links" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-API-KEY"); got != "test-key" {
			t.Errorf("X-API-KEY = %q, want test-key", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		if body["target"] != "https://example.com" || body["customurl"] != "docs" {
			t.Errorf("unexpected request body: %#v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"link-uuid","address":"docs","link":"https://kutt.to/docs","target":"https://example.com"}`)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "test-key")
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.CreateLink(context.Background(), map[string]any{"target": "https://example.com", "customurl": "docs"})
	if err != nil {
		t.Fatal(err)
	}
	if link.ID != "link-uuid" || link.Address != "docs" {
		t.Fatalf("unexpected link response: %#v", link)
	}
}

func TestGetLinkPaginates(t *testing.T) {
	targetID := "target-uuid"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		skip, _ := url.QueryUnescape(r.URL.Query().Get("skip"))
		if r.URL.Query().Get("limit") != "50" {
			t.Errorf("limit = %q, want 50", r.URL.Query().Get("limit"))
		}
		if skip == "0" {
			data := make([]Link, 50)
			for i := range data {
				data[i].ID = fmt.Sprintf("link-%d", i)
			}
			_ = json.NewEncoder(w).Encode(linkPage{Total: 51, Data: data})
			return
		}
		_ = json.NewEncoder(w).Encode(linkPage{Total: 51, Data: []Link{{ID: targetID, Target: "https://example.com"}}})
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api/v2/", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.GetLink(context.Background(), targetID)
	if err != nil {
		t.Fatal(err)
	}
	if link.ID != targetID {
		t.Fatalf("ID = %q, want %q", link.ID, targetID)
	}
}

func TestNewClientRejectsInvalidEndpoint(t *testing.T) {
	for _, endpoint := range []string{"", "kutt.to", "ftp://kutt.to", "https://user:pass@kutt.to", "https://kutt.to?x=1"} {
		if _, err := NewClient(endpoint, "key"); err == nil {
			t.Errorf("NewClient(%q) succeeded, want error", endpoint)
		}
	}
}

func TestRequestReturnsAPIErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid link"}`)
	}))
	defer server.Close()
	client, err := NewClient(server.URL, "test-key")
	if err != nil {
		t.Fatal(err)
	}
	err = client.DeleteLink(context.Background(), "bad-id")
	if err == nil || !strings.Contains(err.Error(), "invalid link") {
		t.Fatalf("error = %v, want Kutt API error", err)
	}
}

func TestClientDoesNotFollowRedirectsWithAPIKey(t *testing.T) {
	var targetCalled atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetCalled.Store(true)
		if got := r.Header.Get("X-API-KEY"); got != "" {
			t.Errorf("redirect forwarded X-API-KEY to another host")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", target.URL)
		w.WriteHeader(http.StatusFound)
	}))
	defer source.Close()
	client, err := NewClient(source.URL, "test-key")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetUser(context.Background()); err == nil {
		t.Fatal("redirect response should be returned as an API error")
	}
	if targetCalled.Load() {
		t.Fatal("client followed an API redirect")
	}
}
