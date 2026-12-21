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
	if len(c.Exercises) != 20 || strings.Join(c.Weekdays(), ",") != "Monday,Tuesday,Thursday,Friday" {
		t.Fatal("unexpected catalog or days")
	}
	expected := map[string]string{
		"Monday":   "back_squat_main bulgarian_split_squat calf_raise walking_lunge",
		"Tuesday":  "bench_press overhead_press incline_db_press lateral_raise db_overhead_triceps_extension",
		"Thursday": "back_squat_easy deadlift romanian_deadlift side_plank",
		"Friday":   "barbell_row single_arm_db_row db_curl rear_delt_fly plank lying_leg_raise hammer_curl",
	}
	for day, want := range expected {
		if got := strings.Join(c.Days[day], " "); got != want {
			t.Errorf("%s: %s", day, got)
		}
	}
	if got := c.Exercises["side_plank"].Prescription(); got != "2–3 × 20–30 seconds/side" {
		t.Fatal(got)
	}
	if r := c.Exercises["romanian_deadlift"]; !r.Optional || r.Sets[0] != 0 {
		t.Fatal("optional RDL minimum")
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
		{"- calf_raise\n    - walking_lunge", "- walking_lunge\n    - calf_raise", ""},
	} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), tc.before, tc.after, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		c, err := Load(path)
		if tc.field == "" {
			if err != nil || c.Days["Monday"][2] != "walking_lunge" {
				t.Errorf("order: %v", err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("%s: %v", tc.after, err)
		}
	}
}
