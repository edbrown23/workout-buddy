package routine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutine(t *testing.T) {
	c, err := Load("../../routine.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Weekdays(), ",") != "Monday,Tuesday,Thursday,Friday" {
		t.Fatal("unexpected catalog or days")
	}
	expected := map[string]string{
		"Monday":   "back_squat_main bulgarian_split_squat calf_raise walking_lunge",
		"Tuesday":  "bench_press overhead_press incline_barbell_bench lateral_raise",
		"Thursday": "back_squat_easy deadlift romanian_deadlift hanging_leg_raise",
		"Friday":   "barbell_row incline_db_press single_arm_db_row db_curl rear_delt_fly hammer_curl",
	}
	for day, want := range expected {
		if got := strings.Join(c.Days[day], " "); got != want {
			t.Errorf("%s: %s", day, got)
		}
	}
	if got := c.Exercises["side_plank"].Prescription(); got != "2–3 × 20–30 seconds/side" {
		t.Fatal(got)
	}
	for _, key := range []string{"romanian_deadlift", "hanging_leg_raise"} {
		if e := c.Exercises[key]; e.Optional || e.Sets[0] != 3 {
			t.Errorf("%s: expected three required sets", key)
		}
	}
	for _, key := range []string{"db_skullcrushers", "bicep_21s", "db_overhead_triceps_extension", "side_plank", "plank", "lying_leg_raise"} {
		if _, ok := c.Exercises[key]; !ok {
			t.Errorf("%s: missing from catalog", key)
		}
	}
}

func TestEdits(t *testing.T) {
	data, err := os.ReadFile("../../routine.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ before, after, field string }{
		{"- calf_raise", "- missing", "days.Monday"},
		{"- calf_raise", "- walking_lunge", "duplicate"},
		{"  calf_raise:", "  walking_lunge:", "walking_lunge"},
		{"unit: reps", "unit: meters", "back_squat_main.unit"},
		{"[3, 3]", "[0, 3]", "back_squat_main.sets"},
		{"[5, 5]", "[6, 4]", "back_squat_main.target"},
		{"increments: [2.5]", "increments: [-1]", "increments"},
		{"sets: [2, 2]\n    target: [12, 12]", "sets: [0, 2]\n    target: [12, 12]", "valid"},
		{"- calf_raise\n    - walking_lunge", "- walking_lunge\n    - calf_raise", ""},
	} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), tc.before, tc.after, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		c, err := Load(path)
		if tc.field == "valid" {
			if err != nil || c.Exercises["walking_lunge"].Sets[0] != 0 {
				t.Errorf("optional zero minimum: %v", err)
			}
		} else if tc.field == "" {
			if err != nil || c.Days["Monday"][2] != "walking_lunge" {
				t.Errorf("order: %v", err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("%s: %v", tc.after, err)
		}
	}
}
