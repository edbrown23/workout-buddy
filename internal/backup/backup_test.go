package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

func TestRows(t *testing.T) {
	zero, top, count, id, weight := int32(0), false, int32(5), int64(7), 205.0
	row := db.BackupRowsRow{WorkoutID: 1, ExerciseID: 2, Prescription: []byte(`{"Name":"Squat","Unit":"reps"}`), SetID: &id, PositionNo: &count, IsTop: &top, Amount: &count, WeightLb: &weight, Notes: "=literal", Rir: &zero}
	other := row
	isTop, heavy := true, 225.0
	other.IsTop = &isTop
	other.WeightLb = &heavy
	empty := db.BackupRowsRow{WorkoutID: 1, ExerciseID: 3, State: "skipped", Prescription: []byte(`{"Name":"Hold","Unit":"seconds_per_side"}`)}
	tabs, err := tables([]db.BackupRowsRow{row, other, empty})
	if err != nil {
		t.Fatal(err)
	}
	first := tabs[0].Rows[1]
	if len(tabs[1].Rows) != 3 || len(tabs[0].Rows) != 3 || first[4] != "205 × 5" || first[5] != "225 × 5" || first[7] != int32(0) || first[8] != nil {
		t.Fatal(tabs)
	}
	data, _ := json.Marshal(update(tabs[0]))
	if !strings.Contains(string(data), `"stringValue":"=literal"`) {
		t.Fatal("notes must be literal")
	}
}

func TestSetupAndTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := credentials{"test", "test", "test", "workbook"}
	if err := save(path, c); err != nil {
		t.Fatal(err)
	}
	if got, err := read(path); err != nil || got != c {
		t.Fatal("config round trip failed")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := read(path); err == nil {
		t.Fatal("accepted public credentials")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			<-r.Context().Done()
			return
		}
		var req struct{ Sheets []object }
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Sheets) != 2 {
			t.Error("missing tabs")
		}
		fmt.Fprint(w, `{"spreadsheetId":"abc"}`)
	}))
	defer srv.Close()
	api := client{srv.Client(), srv.URL}
	if id, err := api.create(t.Context()); err != nil || id != "abc" {
		t.Fatal(id, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := api.write(ctx, "abc", nil); err == nil {
		t.Fatal("timeout was accepted")
	}
}

func TestWorker(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URL")
	if uri == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := t.Context()
	config, err := pgxpool.ParseConfig(uri)
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	// Isolate the fake destination from all existing tables on this connection.
	for _, sql := range []string{
		"CREATE TEMP TABLE workouts(id bigint,revision bigint,completed_at timestamptz,workout_date date,routine_day text)",
		"CREATE TEMP TABLE exercise_logs(id bigint,workout_id bigint,exercise_key text,prescription jsonb,state text,rir integer,notes text,next_lb double precision)",
		"CREATE TEMP TABLE workout_sets(id bigint,exercise_id bigint,position_no integer,is_top boolean,weight_lb double precision,amount integer)",
		"CREATE TEMP TABLE sheet_backups(workbook text PRIMARY KEY,synced_version text,synced_at timestamptz)",
		"INSERT INTO workouts VALUES(1,1,now(),current_date,'Monday'),(2,1,NULL,current_date,'Tuesday')",
		`INSERT INTO exercise_logs VALUES(1,1,'hold','{"Name":"Hold","Unit":"seconds_per_side"}','done',NULL,'note',0),(2,2,'draft','{}','active',NULL,'',NULL)`,
		"INSERT INTO workout_sets VALUES(1,1,1,false,0,30),(2,1,2,false,0,25)",
	} {
		exec(sql)
	}
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			fmt.Fprint(w, `{"sheets":[{"properties":{"title":"Training Log","sheetId":101,"gridProperties":{"rowCount":1000}}},{"properties":{"title":"Sets","sheetId":102,"gridProperties":{"rowCount":1000}}}]}`)
			return
		}
		var req struct {
			Requests []struct {
				UpdateCells *struct {
					Range struct{ SheetID int }
					Rows  []object
				}
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		counts := map[int]int{}
		for _, v := range req.Requests {
			if u := v.UpdateCells; u != nil {
				counts[u.Range.SheetID] = len(u.Rows)
			}
		}
		n := calls.Add(1)
		expected := 3
		if n >= 3 {
			expected = 2
		}
		if counts[101] != 2 || counts[102] != expected {
			t.Errorf("wrong tab sizes %v", counts)
		}
		if n == 1 {
			http.Error(w, "lost response", 503)
			return
		}
		if n == 2 {
			if _, err := pool.Exec(ctx, "DELETE FROM workout_sets WHERE id=2"); err != nil {
				t.Error(err)
			}
			if _, err := pool.Exec(ctx, "UPDATE workouts SET revision=2 WHERE id=1"); err != nil {
				t.Error(err)
			}
		}
		fmt.Fprint(w, "{}")
	}))
	defer srv.Close()
	worker := func() *Worker { return &Worker{pool: pool, id: "fake", remote: client{srv.Client(), srv.URL}} }
	if err := worker().sync(ctx); err == nil {
		t.Fatal("ignored failure")
	}
	for range 3 {
		if err := worker().sync(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 3 {
		t.Fatalf("expected retry, concurrent edit and no duplicate write: %d", calls.Load())
	}
}

func TestPersonalRefresh(t *testing.T) {
	var tokens atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			if r.FormValue("grant_type") != "refresh_token" || r.FormValue("refresh_token") != "sample" {
				t.Error("wrong grant")
			}
			tokens.Add(1)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"access_token":"temporary","token_type":"Bearer","expires_in":3600}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer temporary" {
			t.Error("missing access token")
		}
		fmt.Fprint(w, "{}")
	}))
	defer server.Close()
	cfg := credentials{ClientID: "desktop", ClientSecret: "sample"}.config()
	cfg.Endpoint.TokenURL = server.URL + "/token"
	api := client{cfg.Client(t.Context(), &oauth2.Token{RefreshToken: "sample"}), server.URL}
	for range 2 {
		if err := api.call(t.Context(), "/sheet", nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if tokens.Load() != 1 {
		t.Fatal("expected one refresh")
	}
}

func TestStatusKeepsSuccessfulUploadTime(t *testing.T) {
	w := new(Worker)
	last := time.Date(2026, time.December, 21, 16, 15, 0, 0, time.Local)
	w.state("Sheets backup enabled", last)
	if !strings.Contains(w.Status(), "Google Sheets · Last sync Dec 21, 2026 · 4:15 PM") {
		t.Fatal(w.Status())
	}
	w.state("Sheets backup failed · retrying", time.Time{})
	if !strings.Contains(w.Status(), "retrying") || !strings.Contains(w.Status(), "4:15 PM") {
		t.Fatal(w.Status())
	}
}
