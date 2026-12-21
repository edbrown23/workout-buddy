package main

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/historyimport"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestHistoricalImport(t *testing.T) {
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
	key := rand.Text()
	name := "Old lift"
	// Reserve dates outside the normal fixture range for this test.
	day := time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	for {
		used, err := q.DateOccupied(ctx, pgtype.Date{Time: day, Valid: true})
		if err != nil {
			t.Fatal(err)
		}
		if !used {
			break
		}
		day = day.AddDate(0, 0, 1)
	}
	date := day.Format(time.DateOnly)
	w := 100.0
	e := historyimport.Entry{Ref: "synthetic", Name: name, Key: key, Date: date, Weight: &w, Counts: []int32{5, 5}}
	top := e
	top.Top = true
	top.Ref = "synthetic-top"
	top.Counts = []int32{1}
	top.Notes = "single"
	p := historyimport.Preview{Entries: []historyimport.Entry{e, top}, Seeds: map[string]float64{key: 0}}
	for range 2 {
		if err := historyimport.Apply(ctx, pool, p); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := q.RecentLifts(ctx, key)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rerun: %v %v", rows, err)
	}
	lift := rows[0].ExerciseLog
	sets, err := q.ListSets(ctx, lift.ID)
	if err != nil || len(sets) != 3 || !sets[2].IsTop || !strings.Contains(lift.Notes, "single") {
		t.Fatal("set reconciliation failed")
	}
	if seed, err := q.SeedLoad(ctx, key); err != nil || seed != 0 {
		t.Fatal("zero seed lost")
	}
	if _, err := q.LastDecision(ctx, key); err == nil {
		t.Fatal("invented progression")
	}
	cfg := routine.Config{Exercises: map[string]routine.Exercise{key: {Name: name}}}
	workout, err := q.StartWorkout(ctx, db.StartWorkoutParams{RoutineDay: key, WorkoutDate: pgtype.Date{Time: day.AddDate(0, 0, -1), Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if err := snapshot(ctx, q, workout, cfg, key); err != nil {
		t.Fatal(err)
	}
	items, err := q.ListExercises(ctx, workout)
	if err != nil || len(items) != 1 || items[0].WorkingLb == nil || *items[0].WorkingLb != 0 {
		t.Fatal("seed not used")
	}
	earlier := e
	earlier.Date = day.AddDate(0, 0, 2).Format(time.DateOnly)
	changed := e
	changed.Notes = "different"
	p.Entries = []historyimport.Entry{earlier, changed}
	if err := historyimport.Apply(ctx, pool, p); err == nil {
		t.Fatal("expected changed data conflict")
	}
	rows, err = q.RecentLifts(ctx, key)
	if err != nil || len(rows) != 1 {
		t.Fatal("transaction did not roll back")
	}
	e.Date = day.AddDate(0, 0, -1).Format(time.DateOnly)
	p.Entries = []historyimport.Entry{e}
	if err := historyimport.Apply(ctx, pool, p); err == nil {
		t.Fatal("expected overlap with active workout")
	}
}
