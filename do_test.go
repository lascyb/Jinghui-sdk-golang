package jinghui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDoInjectsAuthAndCachesToken(t *testing.T) {
	var tokenHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token/generate":
			tokenHits.Add(1)
			if r.URL.Query().Get("clientId") != "luck" || r.URL.Query().Get("secret") != "jsiwas" {
				t.Errorf("token query %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"token":"tok-1"}`))
		case "/api/getOrderList":
			if r.Header.Get("Authorization") != "tok-1" {
				t.Errorf("auth %q", r.Header.Get("Authorization"))
			}
			body, _ := io.ReadAll(r.Body)
			var m map[string]any
			if err := json.Unmarshal(body, &m); err != nil {
				t.Errorf("body %s", body)
				return
			}
			if m["sys_number"] != "JH-SASS" || m["user_key"] != "uk" {
				t.Errorf("identity %+v", m)
			}
			if m["sign"] != Sign("luck", "jsiwas") {
				t.Errorf("sign %v", m["sign"])
			}
			if m["page_num"] != "1" {
				t.Errorf("page %+v", m["page_num"])
			}
			_, _ = w.Write([]byte(`{"success":true}`))
		default:
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient("luck", "jsiwas", "uk", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	var resp map[string]any
	if err := c.Do(context.Background(), "/api/getOrderList", map[string]any{"page_num": "1"}, &resp); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(context.Background(), "/api/getOrderList", map[string]any{"page_num": "1"}, &resp); err != nil {
		t.Fatal(err)
	}
	if tokenHits.Load() != 1 {
		t.Fatalf("token hits %d", tokenHits.Load())
	}
}

func TestParseTokenShapes(t *testing.T) {
	cases := []string{
		`aaa.bbb.ccc`,
		`"aaa.bbb.ccc"`,
		`{"token":"aaa.bbb.ccc"}`,
		`{"data":"aaa.bbb.ccc"}`,
		`{"data":{"access_token":"aaa.bbb.ccc"}}`,
	}
	for _, in := range cases {
		got, err := parseToken([]byte(in))
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got != "aaa.bbb.ccc" {
			t.Fatalf("%s: got %q", in, got)
		}
	}
}

func TestDoRefreshOnUnauthorized(t *testing.T) {
	var tokenHits atomic.Int32
	var apiHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token/generate":
			n := tokenHits.Add(1)
			_, _ = fmt.Fprintf(w, `{"token":"tok-%d"}`, n)
		case "/api/getOrderList":
			n := apiHits.Add(1)
			if n == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"expired"}`))
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient("luck", "jsiwas", "uk", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.DoRaw(context.Background(), "/api/getOrderList", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"ok":true}` {
		t.Fatalf("raw %s", raw)
	}
	if tokenHits.Load() != 2 || apiHits.Load() != 2 {
		t.Fatalf("token=%d api=%d", tokenHits.Load(), apiHits.Load())
	}
}
