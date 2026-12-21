package main

import (
	"crypto/rand"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestHistory(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URL")
	if uri == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := t.Context()
	pool, err := connect(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	cfg, err := routine.Load("routine.yaml")
	if err != nil {
		t.Fatal(err)
	}
	key := rand.Text()
	cfg.Exercises[key] = cfg.Exercises["back_squat_main"]
	date := pgtype.Date{Time: time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	seed := func(weight float64, done bool) db.ExerciseLog {
		t.Helper()
		id, err := q.StartWorkout(ctx, db.StartWorkoutParams{RoutineDay: key, WorkoutDate: date})
		if err != nil {
			t.Fatal(err)
		}
		if err = snapshot(ctx, q, id, cfg, key); err != nil {
			t.Fatal(err)
		}
		rows, err := q.ListExercises(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		e := rows[0]
		if !done {
			return e
		}
		if err = q.RecordSet(ctx, db.RecordSetParams{ExerciseID: e.ID, IsTop: true, WeightLb: &weight, Amount: 3}); err != nil {
			t.Fatal(err)
		}
		if err = q.RecordSet(ctx, db.RecordSetParams{ExerciseID: e.ID, Amount: 5}); err != nil {
			t.Fatal(err)
		}
		if _, err = q.SaveSummary(ctx, db.SaveSummaryParams{ID: e.ID, State: "done", NextLb: &weight}); err != nil {
			t.Fatal(err)
		}
		if err = q.FinishWorkout(ctx, id); err != nil {
			t.Fatal(err)
		}
		return e
	}
	older := seed(205, true)
	latest := seed(210, true)
	active := seed(0, false)
	delete(cfg.Exercises, key)
	h := routes(pool, cfg, q.CheckDatabase)
	request := func(path string, fields url.Values, status int) string {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		if fields != nil {
			r = httptest.NewRequest("POST", path, strings.NewReader(fields.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	session := func(e db.ExerciseLog) string { return "/history/session/" + strconv.FormatInt(e.WorkoutID, 10) }
	page := request("/history", nil, 200)
	if strings.Index(page, session(latest)) < 0 || strings.Index(page, session(latest)) >= strings.Index(page, session(older)) || strings.Contains(page, session(active)) {
		t.Fatal("incorrect ordering or active workout visible")
	}
	detail := request(session(older), nil, 200)
	if !strings.Contains(detail, "Back Squat") || !strings.Contains(detail, "Unknown") {
		t.Fatal("missing snapshot or unknown")
	}
	form := func(e db.ExerciseLog) url.Values {
		return url.Values{"exercise": {strconv.FormatInt(e.ID, 10)}, "workout": {strconv.FormatInt(e.WorkoutID, 10)}, "token": {e.RequestID}, "op": {"summary"}, "next": {"202.5"}, "rir": {"0"}, "notes": {"updated"}}
	}
	request("/history/edit", form(active), 409)
	request("/history/edit", form(older), 200)
	request("/history/edit", form(older), 409)
	if n, err := q.LastDecision(ctx, key); err != nil || *n != 210 {
		t.Fatal("older edit changed latest decision")
	}
	sets, err := q.ListSets(ctx, latest.ID)
	if err != nil {
		t.Fatal(err)
	}
	f := form(latest)
	f.Set("op", "edit")
	f.Set("set", strconv.FormatInt(sets[0].ID, 10))
	f.Set("weight", "225")
	f.Set("amount", "4")
	f.Set("top", "on")
	request("/history/edit", f, 200)
	recent := request("/history/lift/"+key, nil, 200)
	if !strings.Contains(recent, "225 lb × 4") || !strings.Contains(recent, "updated") {
		t.Fatal(recent)
	}
	var revision int
	if err := pool.QueryRow(ctx, "SELECT revision FROM workouts WHERE id=$1", older.WorkoutID).Scan(&revision); err != nil || revision != 2 {
		t.Fatal("stale revision did not roll back")
	}
}
