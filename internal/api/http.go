package api

import (
	"io"
	"log"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// NewHandler only accepts GET, including on routes where ServeMux would also allow HEAD.
func NewHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			if v := recover(); v != nil {
				log.Printf("request panic: %v", v)
				w.WriteHeader(http.StatusInternalServerError)
			}
			log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
		}()
		if r.Method == http.MethodGet {
			switch r.URL.Path {
			case "/":
				TrophyHandler(w, r)
				return
			case "//":
				dst := *r.URL
				dst.Path = redirectPath(r, "/")
				http.Redirect(w, r, dst.String(), http.StatusMovedPermanently)
				return
			}
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, "404 page not found")
	})
}

var invalidPrefix = regexp.MustCompile("[^a-zA-Z0-9/-]")

// Keep trailing-slash redirects relative to the public reverse-proxy mount.
func redirectPath(r *http.Request, target string) string {
	prefix := invalidPrefix.ReplaceAllString(path.Clean(r.Header.Get("X-Forwarded-Prefix")), "")
	if prefix == "" {
		return target
	}
	return strings.TrimRight(path.Clean(prefix), "/") + target
}
