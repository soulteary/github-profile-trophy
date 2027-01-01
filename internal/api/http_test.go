package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPRoutes(t *testing.T) {
	handler := NewHandler()
	for _, tc := range []struct {
		method, path                string
		code                        int
		contentType, body, location string
	}{
		{"HEAD", "/", 404, "text/plain", "404 page not found", ""},
		{"GET", "/missing", 404, "text/plain", "404 page not found", ""},
		{"POST", "/", 404, "text/plain", "404 page not found", ""},
		{"GET", "/", 400, "text/html", "username is a required query parameter", ""},
		{"GET", "/?username=", 400, "text/html", "username is a required query parameter", ""},
		{"GET", "//?a=1", 301, "text/html; charset=utf-8", "", "/?a=1"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.code || w.Header().Get("Content-Type") != tc.contentType || w.Header().Get("Location") != tc.location || !strings.Contains(w.Body.String(), tc.body) {
				t.Fatalf("status=%d, headers=%v, body=%q", w.Code, w.Header(), w.Body.String())
			}
		})
	}
}

func TestForwardedRedirect(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "//?x=y", nil)
	r.Header.Set("X-Forwarded-Prefix", "/public")
	NewHandler().ServeHTTP(w, r)
	if got := w.Header().Get("Location"); got != "/public/?x=y" {
		t.Errorf("Location = %q", got)
	}
}

// Stub GitHub at the HTTP transport boundary so the full rendering path runs offline.
type graphQLFixture string

func (data graphQLFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		req.Body.Close()
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(data)))}, nil
}

func TestRenderCard(t *testing.T) {
	t.Setenv("GITHUB_TOKEN1", "fixture")
	t.Setenv("NODE_ENV", "test")
	t.Setenv("CACHE_SECONDS", "3600")
	prev := http.DefaultTransport
	http.DefaultTransport = graphQLFixture(`{"data":{"user":{"createdAt":"2020-01-01T00:00:00Z","repositories":{"totalCount":0,"nodes":[],"pageInfo":{"hasNextPage":false}}}}}`)
	t.Cleanup(func() { http.DefaultTransport = prev })
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, httptest.NewRequest("GET", "/?username=fixture&theme=default", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(w.Header().Get("Cache-Control"), "max-age=") || !strings.Contains(w.Body.String(), "<svg") {
		t.Fatalf("status=%d headers=%v body=%.250s", w.Code, w.Header(), w.Body.String())
	}
}
