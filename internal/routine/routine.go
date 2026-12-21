package routine

import (
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Days      map[string][]string
	Exercises map[string]Exercise
}

type Exercise struct {
	Name         string
	Sets, Target Range
	Unit, Load   string
	RIR          *int
	Increments   []float64
	Optional     bool
	Instructions string
}

type Range []int

func (r Range) String() string {
	if r[0] == r[1] {
		return fmt.Sprint(r[0])
	}
	return fmt.Sprintf("%d–%d", r[0], r[1])
}

func (e Exercise) Prescription() string {
	return fmt.Sprintf("%s × %s %s", e.Sets, e.Target, strings.ReplaceAll(e.Unit, "_per_", "/"))
}

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	var c Config
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return Config{}, fmt.Errorf("%s: expected one YAML document", path)
	}
	if err := c.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

var keyPattern = regexp.MustCompile("^[a-z][a-z0-9_]*$")

func (c Config) validate() error {
	if len(c.Days) == 0 {
		return fmt.Errorf("days: add at least one day")
	}
	for key, e := range c.Exercises {
		if !keyPattern.MatchString(key) {
			return fmt.Errorf("exercises[%q]: use lowercase letters, numbers and underscores, starting with a letter", key)
		}
		if err := e.validate(); err != nil {
			return fmt.Errorf("exercises.%s.%w", key, err)
		}
	}
	for day, keys := range c.Days {
		if !slices.Contains(c.Weekdays(), day) || len(keys) == 0 {
			return fmt.Errorf("days.%s: expected a full weekday with exercises", day)
		}
		seen := map[string]bool{}
		for i, key := range keys {
			if _, ok := c.Exercises[key]; !ok {
				return fmt.Errorf("days.%s[%d]: unknown exercise %q", day, i, key)
			}
			if seen[key] {
				return fmt.Errorf("days.%s[%d]: duplicate exercise %q", day, i, key)
			}
			seen[key] = true
		}
	}
	return nil
}

func (e Exercise) validate() error {
	if strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("name: required")
	}
	for field, r := range map[string]Range{"sets": e.Sets, "target": e.Target} {
		if len(r) != 2 || r[0] < 0 || r[1] < 1 || r[0] > r[1] || r[0] == 0 && !(field == "sets" && e.Optional) {
			return fmt.Errorf("%s: expected [minimum, maximum] with positive values except optional set minimum", field)
		}
	}
	switch e.Unit {
	case "reps", "reps_per_leg", "reps_per_side", "seconds", "seconds_per_side":
	default:
		return fmt.Errorf("unit: unsupported %q", e.Unit)
	}
	switch e.Load {
	case "lb", "per_dumbbell", "bodyweight":
	default:
		return fmt.Errorf("load: unsupported %q", e.Load)
	}
	if e.RIR != nil && *e.RIR < 0 {
		return fmt.Errorf("rir: cannot be negative")
	}
	for i, n := range e.Increments {
		if n <= 0 || math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("increments[%d]: expected positive pounds", i)
		}
	}
	return nil
}

// Weekdays returns configured days in calendar order, starting with Monday.
func (c Config) Weekdays() []string {
	var days []string
	for i := 0; i < 7; i++ {
		day := time.Weekday((i + 1) % 7).String()
		if _, ok := c.Days[day]; ok {
			days = append(days, day)
		}
	}
	return days
}
