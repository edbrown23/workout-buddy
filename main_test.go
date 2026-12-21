package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/edbrown23/workout-buddy/internal/backup"
	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
)

func TestPages(t *testing.T) {
	handler := routes(nil, routine.Config{}, nil)
	for _, path := range []string{"/", "/history", "/progress"} {
		for _, mode := range []string{"full", "fragment", "restore"} {
			r := httptest.NewRequest("GET", path, nil)
			if mode != "full" {
				r.Header.Set("HX-Request", "true")
			}
			if mode == "restore" {
				r.Header.Set("HX-History-Restore-Request", "true")
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, `href="`+path+`" aria-current="page"`) || strings.Contains(body, "<!doctype html>") != (mode != "fragment") {
				t.Errorf("%s %s: %s", path, mode, body)
			}
		}
	}
	for path, want := range map[string]int{"/web/style.css": 200, "/web/htmx.min.js": 200, "/web/index.html": 404, "/missing": 404} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

func TestDatabaseFailures(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	for _, url := range []string{"", "postgres://user:secret@host:invalid", "postgres://user:secret@localhost/test?host=" + t.TempDir()} {
		pool, err := connect(ctx, url)
		if err == nil {
			pool.Close()
			t.Fatal("unexpected connection")
		}
		if strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "DATABASE_URL") {
			t.Fatal("unsafe or unclear connection error")
		}
	}
	w := httptest.NewRecorder()
	routes(nil, routine.Config{}, func(context.Context) (int32, error) { return 0, errors.New("secret") }).ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "secret") {
		t.Fatal("incorrect failure response")
	}
}

func TestPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to an empty disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	pool, err := connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for range 2 {
		if err := migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM goose_db_version WHERE version_id=1 AND is_applied").Scan(&count); err != nil || count != 1 {
			t.Fatalf("baseline count %d, error %v", count, err)
		}
	}
	w := httptest.NewRecorder()
	routes(nil, routine.Config{}, db.New(pool).CheckDatabase).ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
}

func TestSchedule(t *testing.T) {
	cfg, err := routine.Load("routine.yaml")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	routes(nil, cfg, nil).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	html := w.Body.String()
	if strings.Count(html, "<details>") != 20 || !strings.Contains(html, "RIR 4+") || !strings.Contains(html, "seconds/side") {
		t.Fatal(html)
	}
}

func TestDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if got := databaseURL(); got != "postgres://postgres@localhost:5432/workout_buddy" {
		t.Fatal("unexpected local database default")
	}
	const override = "host=other port=5544 dbname=alternate"
	t.Setenv("DATABASE_URL", override)
	if databaseURL() != override {
		t.Fatal("DATABASE_URL override ignored")
	}
}

func TestBackupOff(t *testing.T) {
	h := routes(nil, routine.Config{}, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/backup/status", nil))
	if w.Code != 200 || w.Body.String() != "Sheets backup off" {
		t.Fatal(w.Body.String())
	}
}

func TestLocalEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := loadEnv(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHEETS_CONFIG", "/existing")
	t.Setenv("BUDDY_ENV_TEST", "")
	if err := os.Unsetenv("BUDDY_ENV_TEST"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".env", []byte("SHEETS_CONFIG=/other\nBUDDY_ENV_TEST=loaded\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := loadEnv(); err != nil || os.Getenv("BUDDY_ENV_TEST") != "loaded" || os.Getenv("SHEETS_CONFIG") != "/existing" {
		t.Fatal("incorrect .env precedence")
	}
}

func TestSharedSyncStatus(t *testing.T) {
	h := routes(nil, routine.Config{}, nil)
	for _, path := range []string{"/", "/history", "/progress"} {
		for _, partial := range []bool{false, true} {
			r := httptest.NewRequest("GET", path, nil)
			want := 1
			if partial {
				r.Header.Set("HX-Request", "true")
				want = 0
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if strings.Count(w.Body.String(), `hx-get="/backup/status"`) != want {
				t.Errorf("status count for %s partial=%v", path, partial)
			}
		}
	}
}

func TestWorkbookLink(t *testing.T) {
	path := t.TempDir() + "/sheets.json"
	if err := os.WriteFile(path, []byte(`{"client_id":"demo","client_secret":"private-value","refresh_token":"private-token","workbook":"Example_123-abc"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, config := range []string{"", path} {
		worker := backup.New(t.Context(), nil, config)
		h := appRoutes(nil, routine.Config{}, nil, worker)
		for _, route := range []string{"/", "/history", "/progress"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
			body := w.Body.String()
			link := `href="https://docs.google.com/spreadsheets/d/Example_123-abc/edit" target="_blank" rel="noopener noreferrer"`
			if strings.Contains(body, link) != (config != "") || strings.Contains(body, "private-") {
				t.Errorf("unexpected workbook link or credentials on %s", route)
			}
		}
	}
}
