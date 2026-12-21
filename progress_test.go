package main

import (
	"strings"
	"testing"
	"time"
)

func TestSessionPeaks(t *testing.T) {
	a, b, c := 200., 205., 225.
	date := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	sessions := []performance{
		{Date: date, Unit: "reps", Sets: []effort{{false, &a, 5}, {false, &b, 4}, {false, &b, 5}, {true, &c, 3}}},
		{Date: date, Unit: "reps", Sets: []effort{{false, &a, 8}}},
		{Date: date.AddDate(0, 0, 7), Unit: "reps", Sets: []effort{{false, nil, 10}}},
		{Date: date.AddDate(0, 0, 14), Unit: "reps", Sets: []effort{{false, &b, 5}}},
	}
	tr := chart(sessions, metric(sessions))
	if len(tr.Points) != 4 || len(tr.Lines) != 1 || tr.Unit != "lb" {
		t.Fatal(tr)
	}
	work, top := tr.Points[0], tr.Points[1]
	if work.X != top.X || top.Y >= work.Y || !top.Top || !strings.Contains(work.Label, "205 lb × 5") || !strings.Contains(top.Label, "225 lb × 3") {
		t.Fatal(tr.Points)
	}
	if tr.Points[2].X <= work.X || tr.Points[2].Y <= work.Y {
		t.Fatal("same-day workouts merged or misordered")
	}
	reps := chart(sessions, "reps")
	if len(reps.Points) != 5 || !strings.Contains(reps.Points[3].Label, "? lb × 10") {
		t.Fatal(reps)
	}
}
func TestTimedAndBodyweight(t *testing.T) {
	zero := 0.
	holds := []performance{{Unit: "seconds/side", Sets: []effort{{false, &zero, 30}, {false, &zero, 45}}}}
	tr := chart(holds, metric(holds))
	if tr.Unit != "seconds" || len(tr.Points) != 1 || !strings.Contains(tr.Points[0].Label, "45 seconds/side") {
		t.Fatal(tr)
	}
	holds[0].Unit = "reps"
	if metric(holds) != "reps" {
		t.Fatal("wrong unit")
	}
	if len(chart(nil, "lb").Points) != 0 {
		t.Fatal("empty series")
	}
}
