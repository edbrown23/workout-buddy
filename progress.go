package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
)

type liftOption struct{ Key, Name string }

type progressPage struct {
	Trend     trend
	Reps      []repSeries
	CanToggle bool
	Options   []liftOption
	Selected  liftOption
	Sessions  []performance
}
type performance struct {
	ID    int64
	Date  time.Time
	Unit  string
	RIR   *int32
	Notes string
	Sets  []effort
}
type effort struct {
	Top    bool
	Weight *float64
	Amount int32
}

func (e effort) Label() string {
	switch {
	case e.Weight == nil:
		return fmt.Sprintf("? lb × %d", e.Amount)
	case *e.Weight == 0:
		return fmt.Sprintf("BW × %d", e.Amount)
	default:
		return fmt.Sprintf("%g lb × %d", *e.Weight, e.Amount)
	}
}

func (p *progressPage) load(ctx context.Context, q *db.Queries, key, view string) error {
	lifts, err := q.ProgressExercises(ctx)
	if err != nil {
		return err
	}
	for _, lift := range lifts {
		var plan routine.Exercise
		if err := json.Unmarshal(lift.Prescription, &plan); err != nil {
			return err
		}
		opt := liftOption{lift.ExerciseKey, plan.Name}
		p.Options = append(p.Options, opt)
		if key == opt.Key {
			p.Selected = opt
		}
	}
	if len(p.Options) == 0 {
		return nil
	}
	sort.SliceStable(p.Options, func(i, j int) bool { return p.Options[i].Name < p.Options[j].Name })
	if p.Selected.Key == "" {
		p.Selected = p.Options[0]
	}
	rows, err := q.ProgressSets(ctx, p.Selected.Key)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if len(p.Sessions) == 0 || p.Sessions[len(p.Sessions)-1].ID != r.ExerciseID {
			var plan routine.Exercise
			if err := json.Unmarshal(r.Prescription, &plan); err != nil {
				return err
			}
			p.Sessions = append(p.Sessions, performance{ID: r.ExerciseID, Date: r.WorkoutDate.Time, Unit: strings.ReplaceAll(plan.Unit, "_per_", "/"), RIR: r.Rir, Notes: r.Notes})
		}
		if r.Amount != nil {
			s := &p.Sessions[len(p.Sessions)-1]
			s.Sets = append(s.Sets, effort{*r.IsTop, r.WeightLb, *r.Amount})
		}
	}
	unit := metric(p.Sessions)
	p.CanToggle = unit == "lb"
	if p.CanToggle && view == "reps" {
		unit = "reps"
	}
	if unit == "reps" {
		p.Trend = trend{Unit: unit}
		p.Reps = repCharts(p.Sessions)
	} else {
		p.Trend = chart(p.Sessions, unit)
	}
	slices.Reverse(p.Sessions)
	return nil
}
