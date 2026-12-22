package main

import (
	"fmt"
	"math"
	"strings"
)

type point struct {
	X, Y    float64
	Label   string
	Top     bool
	Session int
}
type guide struct {
	Y     float64
	Label string
}
type trend struct {
	Unit, First, Last string
	Points            []point
	Guides            []guide
	Lines             []string
}

// X positions follow sessions rather than calendar intervals, so separate
// workouts on the same day remain distinguishable.
func chart(sessions []performance, unit string) trend {
	t := trend{Unit: unit}
	low, high := math.Inf(1), math.Inf(-1)
	for i, s := range sessions {
		var peaks [2]*effort
		for j := range s.Sets {
			e := &s.Sets[j]
			slot := 0
			if e.Top {
				slot = 1
			}
			if unit == "lb" && e.Weight == nil {
				continue
			}
			if peaks[slot] == nil || e.score(unit) > peaks[slot].score(unit) || e.score(unit) == peaks[slot].score(unit) && e.Amount > peaks[slot].Amount {
				peaks[slot] = e
			}
		}
		for _, e := range peaks {
			if e == nil {
				continue
			}
			value := e.score(unit)
			low = min(low, value)
			high = max(high, value)
			x := 170.0
			if len(sessions) > 1 {
				x = 42 + float64(i)*264/float64(len(sessions)-1)
			}
			label := s.Date.Format("Jan 2, 2006") + " · " + e.Label() + " " + s.Unit
			t.Points = append(t.Points, point{x, value, label, e.Top, i})
		}
	}
	if len(t.Points) == 0 {
		return t
	}
	t.First = sessions[0].Date.Format("Jan 2, 06")
	if len(sessions) > 1 {
		t.Last = sessions[len(sessions)-1].Date.Format("Jan 2, 06")
	}
	scaleTrend(&t, low, high)
	var previous *point
	for i := range t.Points {
		p := &t.Points[i]
		if p.Top {
			continue
		}
		if previous != nil && previous.Session+1 == p.Session {
			t.Lines = append(t.Lines, fmt.Sprintf("%.2f,%.2f %.2f,%.2f", previous.X, previous.Y, p.X, p.Y))
		}
		previous = p
	}
	return t
}

func scaleTrend(t *trend, low, high float64) {
	step := math.Max(1, math.Ceil((high-low)/4))
	if t.Unit == "lb" && high-low >= 10 {
		step = math.Ceil(step/5) * 5
	}
	bottom := math.Max(0, math.Floor((low+high)/2-2*step))
	if high > bottom+4*step {
		bottom = high - 4*step
	}
	for i := 0; i <= 4; i++ {
		t.Guides = append(t.Guides, guide{144 - 32*float64(i), fmt.Sprintf("%g", bottom+float64(i)*step)})
	}
	for i := range t.Points {
		t.Points[i].Y = 144 - 32*(t.Points[i].Y-bottom)/step
	}
}

func (e effort) score(unit string) float64 {
	if unit == "lb" {
		return *e.Weight
	}
	return float64(e.Amount)
}

func metric(sessions []performance) string {
	for _, s := range sessions {
		if strings.HasPrefix(s.Unit, "seconds") {
			return "seconds"
		}
		for _, e := range s.Sets {
			if e.Weight != nil && *e.Weight > 0 {
				return "lb"
			}
		}
	}
	return "reps"
}
