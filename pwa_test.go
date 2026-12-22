package main

import (
	"encoding/json"
	"image/png"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestInstallable(t *testing.T) {
	h := routes(nil, routine.Config{}, nil)
	get := func(path, contentType string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), contentType) || w.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s: %d %v", path, w.Code, w.Header())
		}
		return w
	}
	size := func(path string) string {
		t.Helper()
		c, err := png.DecodeConfig(get(path, "image/png").Body)
		if err != nil {
			t.Fatal(path, err)
		}
		return strconv.Itoa(c.Width) + "x" + strconv.Itoa(c.Height)
	}
	get("/sw.js", "text/javascript")
	get("/web/icon.svg", "image/svg+xml")
	if got := size("/web/apple-touch-icon.png"); got != "180x180" {
		t.Error("apple icon", got)
	}
	var manifest struct {
		Start   string `json:"start_url"`
		Scope   string
		Display string
		Icons   []struct{ Src, Sizes, Purpose string }
	}
	if err := json.Unmarshal(get("/web/app.webmanifest", "application/manifest+json").Body.Bytes(), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Start != "/" || manifest.Scope != "/" || manifest.Display != "standalone" {
		t.Errorf("%+v", manifest)
	}
	found := map[string]bool{}
	for _, icon := range manifest.Icons {
		if got := size(icon.Src); got != icon.Sizes {
			t.Errorf("%s: %s, want %s", icon.Src, got, icon.Sizes)
		}
		found[icon.Purpose+icon.Sizes] = true
	}
	if !found["any192x192"] || !found["any512x512"] || !found["maskable512x512"] {
		t.Error("missing icons", found)
	}
}

// The image copies only allowlisted files, so a missing pattern would break
// production while every other test passes.
func TestAssetsReachImage(t *testing.T) {
	ignore, err := os.ReadFile(".dockerignore")
	if err != nil {
		t.Fatal(err)
	}
	files, err := assets.ReadDir("web")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		name := f.Name()
		ext := name[strings.LastIndex(name, "."):]
		if !strings.Contains(string(ignore), "!web/*"+ext+"\n") && !strings.Contains(string(ignore), "!web/"+name+"\n") {
			t.Errorf("%s is excluded by .dockerignore", name)
		}
	}
}

func TestPageErrors(t *testing.T) {
	// A closed pool stands in for an unavailable database.
	pool, err := pgxpool.New(t.Context(), "postgres://nobody@127.0.0.1:1/none")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	h := routes(pool, routine.Config{}, nil)
	for _, c := range []struct{ method, path, link string }{
		{"GET", "/", `<a href="">Retry</a>`},
		{"GET", "/history", `<a href="">Retry</a>`},
		{"GET", "/progress?lift=squat", `<a href="">Retry</a>`},
		{"POST", "/workout", `<a href="/">Back to workout</a>`},
		{"POST", "/history/edit", `<a href="/history">Back to history</a>`},
	} {
		for _, partial := range []bool{false, true} {
			r := httptest.NewRequest(c.method, c.path, nil)
			if partial {
				r.Header.Set("HX-Request", "true")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			html := strings.HasPrefix(w.Header().Get("Content-Type"), "text/html")
			if w.Code != 503 || html == partial || strings.Contains(w.Body.String(), c.link) == partial {
				t.Errorf("%s %s partial=%v: %d %s", c.method, c.path, partial, w.Code, w.Body)
			}
		}
	}
}
