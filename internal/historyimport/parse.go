// Package historyimport previews exported workout logs without touching a database.
package historyimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/edbrown23/workout-buddy/internal/routine"
)

const training = "Training Log"

type Review struct {
	TrainingSHA256 string
	CarryDay       bool
	Dates          map[string]string // source reference -> explicit date
	Tops           map[string]bool
	Counts         map[string]string
	UnknownWeight  map[string]bool
}

type Entry struct {
	Ref, Key, Name, Date, Notes string
	RIR                         *int32
	Weight                      *float64
	Counts                      []int32
	Top                         bool
	Raw                         []string
}
type Preview struct {
	Entries  []Entry
	Seeds    map[string]float64
	Issues   []string
	Overlaps int
}

func (p Preview) Summary() string {
	dates, lifts := map[string]bool{}, map[string]bool{}
	sets, tops := 0, 0
	var days []string
	for _, e := range p.Entries {
		if !dates[e.Date] {
			days = append(days, e.Date)
		}
		dates[e.Date] = true
		lifts[e.Date+e.Key] = true
		sets += len(e.Counts)
		if e.Top {
			tops += len(e.Counts)
		}
	}
	slices.Sort(days)
	span := ""
	if len(days) > 0 {
		span = " (" + days[0] + " through " + days[len(days)-1] + ")"
	}
	return fmt.Sprintf("%d source rows ready, %d workouts%s, %d exercise logs, %d sets (%d top), %d seed weights, %d overlaps, %d issues", len(p.Entries), len(dates), span, len(lifts), sets, tops, len(p.Seeds), p.Overlaps, len(p.Issues))
}

func date(s string) (time.Time, error) {
	for _, layout := range []string{time.DateOnly, "1/2/2006", "Jan 2, 2006", "January 2, 2006"} {
		if d, err := time.Parse(layout, s); err == nil {
			return d, nil
		}
	}
	return time.Time{}, errors.New("invalid date")
}
func pounds(s string) (float64, error) {
	w, err := strconv.ParseFloat(s, 64)
	if err != nil || w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
		return 0, errors.New("ambiguous weight")
	}
	return w, nil
}
func cell(row []string, i int) string {
	if i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}
func rows(dir, name, expected string) ([][]string, error) {
	f, err := os.ReadFile(filepath.Join(dir, name+".csv"))
	if err != nil {
		return nil, err
	}
	if name == training && expected != "" && fmt.Sprintf("%x", sha256.Sum256(f)) != expected {
		return nil, errors.New("Training Log changed: review row overrides before importing")
	}
	r := csv.NewReader(bytes.NewReader(f))
	r.FieldsPerRecord = -1
	return r.ReadAll()
}

type calendar struct {
	monday, last time.Time
}

func (c *calendar) resolve(ref string, row []string, v Review) (time.Time, error) {
	raw, day := cell(row, 0), cell(row, 1)
	if raw == "" {
		raw = v.Dates[ref]
	}
	if raw != "" {
		d, err := date(raw)
		if err != nil || day != "" && d.Format("Mon") != day {
			*c = calendar{}
			return time.Time{}, errors.New("invalid date or weekday mismatch")
		}
		if d.Weekday() == time.Monday {
			c.monday = d
		} else if !c.monday.IsZero() && d.AddDate(0, 0, -(int(d.Weekday())+6)%7) != c.monday {
			c.monday = time.Time{}
		}
		c.last = d
		return d, nil
	}
	if day == "" && v.CarryDay && !c.last.IsZero() {
		return c.last, nil
	}
	if c.monday.IsZero() {
		return time.Time{}, errors.New("missing Monday anchor")
	}
	offset := slices.Index([]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, day)
	if offset < 0 {
		return time.Time{}, errors.New("missing or invalid weekday")
	}
	d := c.monday.AddDate(0, 0, offset)
	if d.Before(c.last) {
		*c = calendar{}
		return time.Time{}, errors.New("weekday moved backwards without date")
	}
	c.last = d
	return d, nil
}

func parseEntry(ref string, row []string, v Review) (Entry, error) {
	e := Entry{Ref: ref, Raw: row, Top: v.Tops[ref]}
	var notes []string
	add := func(label, value string) {
		if value != "" {
			notes = append(notes, label+value)
		}
	}
	weight, reps := cell(row, 3), cell(row, 4)
	add("", cell(row, 9))
	add("Recovery: ", cell(row, 6))
	add("Decision: ", cell(row, 7))
	add("Rest: ", cell(row, 8))
	if s := cell(row, 5); s != "" {
		if n, err := strconv.ParseInt(s, 10, 32); err == nil && n >= 0 && n <= 100 {
			rir := int32(n)
			e.RIR = &rir
		} else {
			add("Original RIR: ", s)
		}
	}
	if weight != "" {
		if v.UnknownWeight[ref] {
			add("Original load: ", weight)
		} else {
			w, err := pounds(weight)
			if err != nil {
				return e, err
			}
			e.Weight = &w
		}
	}
	if corrected, ok := v.Counts[ref]; ok {
		add("Original reps: ", reps)
		reps = corrected
		if reps == "" && cell(row, 4) == "0" {
			add("Attempt: ", weight+" lb × 0 (no completed sets)")
			e.Notes = strings.Join(notes, "\n")
			return e, nil
		}
	}
	for _, s := range strings.Split(reps, ",") {
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
		if err != nil || n < 1 {
			return e, errors.New("ambiguous count or zero attempt")
		}
		e.Counts = append(e.Counts, int32(n))
	}
	e.Notes = strings.Join(notes, "\n")
	return e, nil
}

func Read(dir string, cfg routine.Config) (Preview, error) {
	p := Preview{Seeds: map[string]float64{}}
	var review Review
	data, err := os.ReadFile(filepath.Join(dir, "review.json"))
	if err == nil {
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&review); err != nil {
			return p, err
		}
	} else if !os.IsNotExist(err) {
		return p, err
	}
	names := map[string]string{"Pull-Up": "pull_up"}
	for key, e := range cfg.Exercises {
		if prior := names[e.Name]; prior != "" && prior != key {
			return p, fmt.Errorf("ambiguous exercise name %q", e.Name)
		}
		names[e.Name] = key
	}
	seen := map[string]string{}

	for _, tab := range []string{training, "Lift Controls"} {
		records, err := rows(dir, tab, review.TrainingSHA256)
		if err != nil {
			return p, err
		}
		header, col := 4, 2
		if tab == "Lift Controls" {
			col = 0
		}
		if len(records) < header || cell(records[header-1], col) != "Exercise" {
			return p, fmt.Errorf("%s: unexpected columns", tab)
		}
		if tab == training && (cell(records[3], 0) != "Date" || cell(records[3], 1) != "Day" || cell(records[3], 3) != "Actual load (lb)" || cell(records[3], 4) != "Reps / set") {
			return p, errors.New("unexpected Training Log header")
		}
		if tab == "Lift Controls" && cell(records[3], 1) != "Next load (lb)" {
			return p, errors.New("unexpected Lift Controls header")
		}
		var cal calendar
		for i, row := range records[header:] {
			if strings.TrimSpace(strings.Join(row, "")) == "" {
				continue
			}
			ref := fmt.Sprintf("%s:%d", tab, i+header+1)
			issue := func(msg string) { p.Issues = append(p.Issues, ref+" — "+msg) }
			name := cell(row, col)
			key := names[name]
			if tab == "Lift Controls" {
				if cell(row, 1) == "" {
					continue
				}
				if key == "" {
					issue("unmapped lift")
					continue
				}
				w, err := pounds(cell(row, 1))
				if err != nil {
					issue(err.Error())
					continue
				}
				if _, ok := p.Seeds[key]; ok {
					issue("duplicate seed")
					continue
				}
				p.Seeds[key] = w
				continue
			}
			d, err := cal.resolve(ref, row, review)
			if err != nil {
				issue(err.Error())
				continue
			}
			if key == "" {
				issue("unmapped lift")
				continue
			}
			e, err := parseEntry(ref, row, review)
			if err != nil {
				issue(err.Error())
				continue
			}
			e.Key, e.Name, e.Date = key, name, d.Format(time.DateOnly)
			k := e.Date + key
			if e.Top {
				if seen[k] == "" || len(e.Counts) != 1 {
					issue("top set needs an earlier matching lift and one count")
					continue
				}
			} else if prior := seen[k]; prior != "" {
				p.Overlaps++
				issue("same lift and day as " + prior)
				continue
			} else {
				seen[k] = ref
			}
			p.Entries = append(p.Entries, e)
		}
	}
	return p, nil
}
