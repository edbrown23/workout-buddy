package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

var errorPage = template.Must(template.ParseFS(assets, "web/error.html"))

// pageError gives full-page failures a way back, since an installed app has no
// browser controls. HTMX requests keep the plain message shown inside a card.
func pageError(w http.ResponseWriter, r *http.Request, message string, code int) {
	if r.Header.Get("HX-Request") == "true" {
		http.Error(w, message, code)
		return
	}
	// An empty link retries the same page. Never offer to resubmit a save.
	data := struct{ Message, Link, Label string }{message, "", "Retry"}
	if r.Method != http.MethodGet {
		data.Link, data.Label = "/", "Back to workout"
		if strings.HasPrefix(r.URL.Path, "/history") {
			data.Link, data.Label = "/history", "Back to history"
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := errorPage.Execute(w, data); err != nil {
		log.Print("could not render error page")
	}
}

func assetRoutes(mux *http.ServeMux) {
	for path, file := range map[string]string{
		"/web/workout.js":           "web/workout.js",
		"/web/style.css":            "web/style.css",
		"/web/htmx.min.js":          "web/htmx.min.js",
		"/web/app.webmanifest":      "web/app.webmanifest",
		"/web/icon.svg":             "web/icon.svg",
		"/web/icon-192.png":         "web/icon-192.png",
		"/web/icon-512.png":         "web/icon-512.png",
		"/web/apple-touch-icon.png": "web/apple-touch-icon.png",
		// A worker only controls pages at or below its own path.
		"/sw.js": "web/sw.js",
	} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			if strings.HasSuffix(file, ".webmanifest") {
				w.Header().Set("Content-Type", "application/manifest+json")
			}
			http.ServeFileFS(w, r, assets, file)
		})
	}
}
