package historyimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edbrown23/workout-buddy/internal/routine"
)

func TestPreview(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("Lift Controls.csv", "title\nsubtitle\ninfo\nExercise,Next load (lb)\nExample,0\n")
	write("Previous Log.csv", "unreadable,ignored")
	write("Training Log.csv", `title
subtitle
info
Date,Day,Exercise,Actual load (lb),Reps / set,Fewest reps left,Hip/back response,Next decision,Rest (min),Notes / next-day recovery
12/7/2026,Mon,Example,55,"5,5",1-2,,Hold,90s,ok
,,Example,75,1,0
,Thu,Example,42.5?,0
,Fri,Pull-Up,,"5,4+1 negative",46024
`)
	cfg := routine.Config{Exercises: map[string]routine.Exercise{"example": {Name: "Example"}}}
	p, err := Read(dir, cfg)
	if err != nil || len(p.Issues) != 3 {
		t.Fatalf("unexpected preview %v %v", p, err)
	}
	write("review.json", `{"CarryDay":true,"Tops":{"Training Log:6":true},"Counts":{"Training Log:7":"","Training Log:8":"5,4"},"UnknownWeight":{"Training Log:7":true}}`)
	p, err = Read(dir, cfg)
	if err != nil || len(p.Issues) != 0 || len(p.Entries) != 4 {
		t.Fatalf("%v %v", p, err)
	}
	if p.Entries[2].Date != "2026-12-10" || p.Entries[3].Date != "2026-12-11" || !p.Entries[1].Top || p.Entries[2].Weight != nil {
		t.Fatal("bad reviewed values")
	}
	if p.Entries[0].RIR != nil || !strings.Contains(p.Entries[0].Notes, "1-2") || p.Entries[3].RIR != nil || !strings.Contains(p.Entries[3].Notes, "46024") {
		t.Fatal("raw RIR lost")
	}
	if len(p.Entries[2].Counts) != 0 || !strings.Contains(p.Entries[3].Notes, "negative") || len(p.Seeds) != 1 {
		t.Fatal("count or seed error")
	}
	write("review.json", "{}")
	write("Training Log.csv", "title\nsubtitle\ninfo\nDate,Day,Exercise,Actual load (lb),Reps / set\n12/10/2026,Thu,Example,5,5\n,Fri,Example,5,5\n12/14/2026,Mon,Example,5,5\n,Mon,Example,5,5\n12/15/2026,Thu,Example,5,5\n")
	p, err = Read(dir, cfg)
	if err != nil || len(p.Issues) != 3 || p.Overlaps != 1 {
		t.Fatalf("%v %v", p, err)
	}
}
