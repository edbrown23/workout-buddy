package historyimport

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Apply(ctx context.Context, pool *pgxpool.Pool, p Preview) error {
	if len(p.Issues) > 0 || len(p.Entries) == 0 {
		return errors.New("unresolved or empty import")
	}
	byDate := map[string][]Entry{}
	var dates []string
	for _, e := range p.Entries {
		if _, ok := byDate[e.Date]; !ok {
			dates = append(dates, e.Date)
		}
		byDate[e.Date] = append(byDate[e.Date], e)
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Serialize the date conflict check with normal session creation.
		if _, err := tx.Exec(ctx, "LOCK TABLE workouts IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		q := db.New(tx)
		for _, day := range dates {
			if err := applyDay(ctx, q, day, byDate[day]); err != nil {
				return fmt.Errorf("%s: %w", day, err)
			}
		}
		for key, w := range p.Seeds {
			if err := q.InsertSeed(ctx, db.InsertSeedParams{ExerciseKey: key, WeightLb: w}); err != nil {
				return err
			}
			existing, err := q.SeedLoad(ctx, key)
			if err != nil {
				return err
			}
			if existing != w {
				return fmt.Errorf("existing seed differs for %s", key)
			}
		}
		return nil
	})
}

func applyDay(ctx context.Context, q *db.Queries, day string, entries []Entry) error {
	d, err := date(day)
	if err != nil {
		return err
	}
	dt := pgtype.Date{Time: d, Valid: true}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	identical, err := q.MatchingImport(ctx, db.MatchingImportParams{SourceDate: dt, Payload: string(data)})
	if err == nil {
		if identical {
			return nil
		}
		return errors.New("source changed since import")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	used, err := q.DateOccupied(ctx, dt)
	if err != nil {
		return err
	}
	if used {
		return errors.New("existing workout on this date")
	}
	id, err := q.InsertHistoricalWorkout(ctx, db.InsertHistoricalWorkoutParams{RoutineDay: d.Weekday().String(), WorkoutDate: dt, StartedAt: pgtype.Timestamptz{Time: d, Valid: true}})
	if err != nil {
		return err
	}
	lifts := map[string]int64{}
	for _, e := range entries {
		if e.Top {
			continue
		}
		notes := e.Notes
		for _, extra := range entries {
			if !extra.Top || extra.Key != e.Key {
				continue
			}
			note := "Top set"
			if extra.RIR != nil {
				note += fmt.Sprintf(" · RIR %d", *extra.RIR)
			}
			notes = strings.TrimSpace(notes + "\n" + note + "\n" + extra.Notes)
		}
		// A recorded performance does not tell us the historical prescription.
		snapshot, err := json.Marshal(routine.Exercise{Name: e.Name, Unit: "reps"})
		if err != nil {
			return err
		}
		lift, err := q.InsertHistoricalLift(ctx, db.InsertHistoricalLiftParams{WorkoutID: id, ExerciseKey: e.Key, WorkingLb: e.Weight, RequestID: rand.Text(), Rir: e.RIR, Notes: notes, Snapshot: string(snapshot)})
		if err != nil {
			return err
		}
		lifts[e.Key] = lift
	}
	for _, e := range entries {
		for _, n := range e.Counts {
			if err := q.RecordSet(ctx, db.RecordSetParams{ExerciseID: lifts[e.Key], IsTop: e.Top, WeightLb: e.Weight, Amount: n}); err != nil {
				return err
			}
		}
	}
	return q.RememberImport(ctx, db.RememberImportParams{WorkoutID: id, SourceDate: dt, Payload: string(data)})
}
