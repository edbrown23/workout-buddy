package main

import (
	"fmt"
	"math"
)

type repSegment struct {
	Start      int
	X          float64
	Date, Load string
}

type repSeries struct {
	trend
	Set, Width int
	Segments   []repSegment
}

// Working sets are numbered in recorded order, ignoring top sets. All panels
// share their axes; separate panels keep equal rep counts visible.
func repCharts(sessions []performance) []repSeries {
	var series []repSeries
	var weights []*float64
	low, high := math.Inf(1), math.Inf(-1)
	width := max(320, 56+48*(len(sessions)-1))
	for session, s := range sessions {
		set := 0
		for _, e := range s.Sets {
			if e.Top {
				continue
			}
			if set == len(series) {
				series = append(series, repSeries{trend: trend{Unit: "reps"}, Set: set + 1, Width: width})
				weights = append(weights, nil)
			}
			r := &series[set]
			x := float64(width) / 2
			if len(sessions) > 1 {
				x = 42 + float64(session)*float64(width-56)/float64(len(sessions)-1)
			}
			n := len(r.Points)
			// Unknown loads cannot establish continuity, even with another unknown.
			if n == 0 || r.Points[n-1].Session+1 != session || weights[set] == nil || e.Weight == nil || *weights[set] != *e.Weight {
				load := "Unknown load"
				if e.Weight != nil {
					load = "BW"
					if *e.Weight != 0 {
						load = fmt.Sprintf("%g lb", *e.Weight)
					}
				}
				r.Segments = append(r.Segments, repSegment{n, x, s.Date.Format("Jan 2, 2006"), load})
			}
			value := float64(e.Amount)
			low, high = min(low, value), max(high, value)
			label := s.Date.Format("Jan 2, 2006") + " · " + e.Label() + " " + s.Unit
			r.Points = append(r.Points, point{X: x, Y: value, Label: label, Session: session})
			weights[set] = e.Weight
			set++
		}
	}
	for i := range series {
		r := &series[i]
		r.First = sessions[0].Date.Format("Jan 2, 06")
		if len(sessions) > 1 {
			r.Last = sessions[len(sessions)-1].Date.Format("Jan 2, 06")
		}
		scaleTrend(&r.trend, low, high)
		segment := 0
		for j := 1; j < len(r.Points); j++ {
			if segment+1 < len(r.Segments) && r.Segments[segment+1].Start == j {
				segment++
				continue
			}
			previous, p := &r.Points[j-1], &r.Points[j]
			r.Lines = append(r.Lines, fmt.Sprintf("%.2f,%.2f %.2f,%.2f", previous.X, previous.Y, p.X, p.Y))
		}
	}
	return series
}
