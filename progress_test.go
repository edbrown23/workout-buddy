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

func TestRepProgressionCycle(t *testing.T) {
	a, b := 10., 15.
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	counts := [][3]int32{{6, 6, 4}, {6, 6, 5}, {6, 6, 6}, {4, 4, 3}, {5, 5, 4}}
	var sessions []performance
	for i, reps := range counts {
		weight := &a
		if i >= 3 {
			weight = &b
		}
		s := performance{Date: date.AddDate(0, 0, 7*i), Unit: "reps"}
		for _, count := range reps {
			s.Sets = append(s.Sets, effort{Weight: weight, Amount: count})
		}
		sessions = append(sessions, s)
	}
	series := repCharts(sessions)
	if len(series) != 3 {
		t.Fatalf("want three working-set series: %+v", series)
	}
	for set, r := range series {
		if r.Set != set+1 || len(r.Points) != 5 || len(r.Segments) != 2 || r.Segments[1].Start != 3 || len(r.Lines) != 3 {
			t.Fatalf("set %d: lost points or connected across a load change: %+v", set+1, r)
		}
		for session, p := range r.Points {
			// Shared scale is 2..6 reps, with one-rep ticks 32 pixels apart.
			wantY := 144 - 32*float64(counts[session][set]-2)
			if p.Y != wantY || p.Session != session || p.X != series[0].Points[session].X {
				t.Fatalf("set %d session %d: want y=%g, got %+v", set+1, session, wantY, p)
			}
		}
		if r.Segments[0].Load != "10 lb" || r.Segments[1].Load != "15 lb" {
			t.Fatalf("load cycle mislabeled: %+v", r.Segments)
		}
	}
	// A history correction removes this load boundary and changes its rep point.
	for i := range sessions[3].Sets {
		sessions[3].Sets[i].Weight = &a
		sessions[3].Sets[i].Amount = 6
	}
	corrected := repCharts(sessions)
	for set, r := range corrected {
		if r.Segments[1].Start != 4 || r.Points[3].Y != r.Points[2].Y {
			t.Fatalf("set %d did not reflect correction: %+v", set+1, r)
		}
	}
}

func TestRepMixedLoadsAndMissingSets(t *testing.T) {
	a, b := 10., 15.
	sessions := []performance{
		{Sets: []effort{{true, &b, 2}, {false, &a, 6}, {false, &a, 4}}},
		{Sets: []effort{{false, &b, 4}, {true, &b, 2}, {false, &a, 5}}},
		{Sets: []effort{{false, &b, 5}}},
		{Sets: []effort{{false, &b, 6}, {false, &a, 6}}},
	}
	series := repCharts(sessions)
	if len(series) != 2 {
		t.Fatalf("top sets became working sets: %+v", series)
	}
	first, second := series[0], series[1]
	if len(first.Segments) != 2 || first.Segments[1].Start != 1 || len(first.Lines) != 2 {
		t.Fatalf("first set's load change was lost: %+v", first)
	}
	if len(second.Points) != 3 || second.Points[2].Session != 3 || len(second.Lines) != 1 || len(second.Segments) != 2 || second.Segments[1].Start != 2 {
		t.Fatalf("missing second set was plotted or bridged: %+v", second)
	}
	if first.Points[0].Y != first.Points[3].Y || second.Points[0].Y <= second.Points[1].Y || second.Points[1].Y <= second.Points[2].Y {
		t.Fatal("working sets were reordered or peaks replaced their counts")
	}
}

func TestRepUnknownBodyweightAndTopOnly(t *testing.T) {
	bw := 0.
	sessions := []performance{
		{Sets: []effort{{false, &bw, 4}}},
		{Sets: []effort{{false, &bw, 5}}},
		{Sets: []effort{{false, nil, 6}}},
		{Sets: []effort{{false, nil, 6}}},
		{Sets: []effort{{true, &bw, 8}}},
		{Sets: []effort{{false, &bw, 6}}},
	}
	series := repCharts(sessions)
	if len(series) != 1 {
		t.Fatalf("want only the working set: %+v", series)
	}
	r := series[0]
	if len(r.Points) != 5 || len(r.Lines) != 1 || len(r.Segments) != 4 {
		t.Fatalf("unknown loads or top-only gaps were connected: %+v", r)
	}
	for i, start := range []int{0, 2, 3, 4} {
		if r.Segments[i].Start != start {
			t.Fatalf("segment %d starts at %d, want %d", i, r.Segments[i].Start, start)
		}
	}
	if r.Segments[0].Load != "BW" || r.Segments[1].Load == r.Segments[0].Load || r.Points[4].Session != 5 {
		t.Fatal("bodyweight, unknown loads or session positions conflated")
	}
	if len(repCharts(sessions[4:5])) != 0 || len(repCharts(nil)) != 0 {
		t.Fatal("fabricated working-set points for empty or top-only history")
	}
}
