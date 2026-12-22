package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type screen struct {
	Progress  progressPage
	History   historyPage
	Title     string
	Routine   routine.Config
	Today     string
	Session   db.Workout
	Cards     []card
	Available map[string]routine.Exercise
}
type card struct {
	db.ExerciseLog
	Plan     routine.Exercise
	Sets     []db.WorkoutSet
	Open     bool
	Previous *card
}

func (c card) Choices() []int {
	step := 1
	if strings.HasPrefix(c.Plan.Unit, "seconds") {
		step = 5
	}
	first := max(1, c.Plan.Target[1]-2*step)
	return []int{first, first + step, first + 2*step, first + 3*step, first + 4*step}
}

func storedCard(ctx context.Context, q *db.Queries, e db.ExerciseLog) (card, error) {
	c := card{ExerciseLog: e, Open: e.State == "active"}
	if err := json.Unmarshal(e.Prescription, &c.Plan); err != nil {
		return c, err
	}
	sets, err := q.ListSets(ctx, e.ID)
	c.Sets = sets
	return c, err
}

func readCard(ctx context.Context, q *db.Queries, e db.ExerciseLog) (card, error) {
	c, err := storedCard(ctx, q, e)
	if err != nil {
		return c, err
	}
	previous, err := q.PreviousExercise(ctx, e.ExerciseKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	c.Previous = &card{ExerciseLog: previous}
	if err := json.Unmarshal(previous.Prescription, &c.Previous.Plan); err != nil {
		return c, err
	}
	c.Previous.Sets, err = q.ListSets(ctx, previous.ID)
	return c, err
}

func (s *screen) load(ctx context.Context, pool *pgxpool.Pool) error {
	// Keep the request token and displayed sets on the same snapshot.
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		q := db.New(tx)
		w, err := q.CurrentWorkout(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		s.Session = w
		entries, err := q.ListExercises(ctx, w.ID)
		if err != nil {
			return err
		}
		s.Available = make(map[string]routine.Exercise)
		for k, v := range s.Routine.Exercises {
			s.Available[k] = v
		}
		opened := false
		for _, e := range entries {
			c, err := readCard(ctx, q, e)
			if err != nil {
				return err
			}
			c.Open = !opened && e.State == "active"
			opened = opened || c.Open
			s.Cards = append(s.Cards, c)
			delete(s.Available, e.ExerciseKey)
		}
		return nil
	})
}

var invalid = errors.New("invalid workout input")

func snapshot(ctx context.Context, q *db.Queries, w int64, cfg routine.Config, key string) error {
	plan, ok := cfg.Exercises[key]
	if !ok {
		return invalid
	}
	data, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	weight, err := q.LastDecision(ctx, key)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if weight == nil {
		seed, err := q.SeedLoad(ctx, key)
		if err == nil {
			weight = &seed
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	if weight == nil && plan.Load == "bodyweight" {
		weight = new(float64)
	}
	return q.AddExercise(ctx, db.AddExerciseParams{WorkoutID: w, ExerciseKey: key, Prescription: string(data), WorkingLb: weight, RequestID: rand.Text()})
}

func changeSet(ctx context.Context, q *db.Queries, e *db.ExerciseLog, f url.Values) error {
	op := f.Get("op")
	if op == "" && f.Has("amount") {
		op = "work"
	}
	setID, _ := strconv.ParseInt(f.Get("set"), 10, 64)
	if op == "delete" {
		n, err := q.DeleteSet(ctx, db.DeleteSetParams{ID: setID, ExerciseID: e.ID})
		if err == nil && n == 0 {
			return invalid
		}
		return err
	}
	weight, err := strconv.ParseFloat(f.Get("weight"), 64)
	if err != nil || weight < 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
		return invalid
	}
	if op == "work" || op == "weight" {
		e.WorkingLb = &weight
		if err = q.WorkingWeight(ctx, db.WorkingWeightParams{ID: e.ID, WorkingLb: &weight}); err != nil {
			return err
		}
		if op == "weight" {
			return nil
		}
	}
	amount, err := strconv.ParseInt(f.Get("amount"), 10, 32)
	if err != nil || amount < 1 {
		return invalid
	}
	switch op {
	case "work", "top":
		return q.RecordSet(ctx, db.RecordSetParams{ExerciseID: e.ID, IsTop: op == "top", WeightLb: &weight, Amount: int32(amount)})
	case "edit":
		n, err := q.EditSet(ctx, db.EditSetParams{ID: setID, ExerciseID: e.ID, IsTop: f.Has("top"), WeightLb: &weight, Amount: int32(amount)})
		if err == nil && n == 0 {
			return invalid
		}
		return err
	}
	return invalid
}

func workoutHandler(pool *pgxpool.Pool, cfg routine.Config, views *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if r.ParseForm() != nil {
			pageError(w, r, "Check form fields", 400)
			return
		}
		f := r.PostForm
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		var result card
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			q := db.New(tx)
			if f.Get("op") == "start" {
				day := f.Get("day")
				if len(cfg.Days[day]) == 0 {
					return invalid
				}
				id, err := q.StartWorkout(ctx, db.StartWorkoutParams{RoutineDay: day, WorkoutDate: pgtype.Date{Time: time.Now(), Valid: true}})
				if err != nil {
					return err
				}
				// Resuming must never apply new YAML to an existing workout.
				entries, err := q.ListExercises(ctx, id)
				if err != nil || len(entries) > 0 {
					return err
				}
				for _, key := range cfg.Days[day] {
					if err := snapshot(ctx, q, id, cfg, key); err != nil {
						return err
					}
				}
				return nil
			}
			id, _ := strconv.ParseInt(f.Get("workout"), 10, 64)
			if _, err := q.TouchWorkout(ctx, id); err != nil {
				return err
			}
			if f.Get("op") == "end" {
				return finishWorkout(ctx, q, id, f.Has("skip_remaining"))
			}
			if f.Get("op") == "add" {
				return snapshot(ctx, q, id, cfg, f.Get("key"))
			}
			exercise, _ := strconv.ParseInt(f.Get("exercise"), 10, 64)
			// Consume a one-use card token in the same transaction as the write.
			entry, err := q.ClaimCard(ctx, db.ClaimCardParams{ID: exercise, WorkoutID: id, Token: f.Get("token"), NextToken: rand.Text()})
			if err != nil {
				return err
			}
			if err := updateExercise(ctx, q, &entry, f); err != nil {
				return err
			}
			result, err = readCard(ctx, q, entry)
			return err
		})
		switch {
		case errors.Is(err, unfinished):
			pageError(w, r, unfinished.Error(), 422)
		case errors.Is(err, invalid):
			pageError(w, r, "Check the exercise state, weight, and count.", 422)
		case errors.Is(err, pgx.ErrNoRows):
			pageError(w, r, "Workout changed. Reload to check saved sets.", 409)
		case err != nil:
			pageError(w, r, "Save unconfirmed. Reload to check saved sets.", 503)
		case f.Get("op") == "end" && r.Header.Get("HX-Request") == "true":
			w.Header().Set("HX-Redirect", "/")
			w.WriteHeader(200)
		case result.ID != 0 && r.Header.Get("HX-Request") == "true":
			if views.ExecuteTemplate(w, "card", result) != nil {
				return
			}
		default:
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}
