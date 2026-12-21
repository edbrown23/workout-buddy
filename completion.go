package main

import (
	"context"
	"errors"
	"math"
	"net/url"
	"strconv"

	"github.com/edbrown23/workout-buddy/internal/db"
)

var unfinished = errors.New("finish logged exercises and confirm skipping untouched exercises")

func updateExercise(ctx context.Context, q *db.Queries, e *db.ExerciseLog, f url.Values) error {
	op := f.Get("op")
	summary := db.SaveSummaryParams{ID: e.ID}
	if op == "reopen" && e.State != "active" {
		summary.State = "active"
		summary.Rir, summary.Notes, summary.NextLb = e.Rir, e.Notes, e.NextLb
	} else if e.State != "active" {
		return invalid
	} else if op == "finish" || op == "skip" {
		sets, err := q.ListSets(ctx, e.ID)
		if err != nil {
			return err
		}
		if op == "skip" {
			if len(sets) > 0 {
				return invalid
			}
			summary.State = "skipped"
		} else {
			if len(sets) == 0 {
				return invalid
			}
			summary, err = summaryFields(e.ID, f)
			if err != nil || summary.NextLb == nil {
				return invalid
			}
		}
	} else {
		return changeSet(ctx, q, e, f)
	}
	saved, err := q.SaveSummary(ctx, summary)
	if err == nil {
		*e = saved
	}
	return err
}

// TouchWorkout holds the parent row lock until all child checks and writes commit.
func finishWorkout(ctx context.Context, q *db.Queries, id int64, skip bool) error {
	entries, err := q.ListExercises(ctx, id)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.State != "active" {
			continue
		}
		sets, err := q.ListSets(ctx, e.ID)
		if err != nil {
			return err
		}
		if len(sets) > 0 || !skip {
			return unfinished
		}
	}
	if err := q.SkipRemaining(ctx, id); err != nil {
		return err
	}
	return q.FinishWorkout(ctx, id)
}

func summaryFields(id int64, f url.Values) (db.SaveSummaryParams, error) {
	summary := db.SaveSummaryParams{ID: id}
	summary.State = "done"
	summary.Notes = f.Get("notes")
	if raw := f.Get("rir"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 0 {
			return summary, invalid
		}
		rir := int32(n)
		summary.Rir = &rir
	}
	if f.Get("next") == "" {
		return summary, nil
	}
	weight, err := strconv.ParseFloat(f.Get("next"), 64)
	if err != nil || weight < 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
		return summary, invalid
	}
	summary.NextLb = &weight
	return summary, nil
}
