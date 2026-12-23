package main

import (
	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestLogging(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URL")
	if uri == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := t.Context()
	pool, err := connect(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// Isolate the test in its own routine without deleting user data.
	cfg, err := routine.Load("routine.yaml")
	if err != nil {
		t.Fatal(err)
	}
	day := "Test-" + strconv.FormatInt(int64(os.Getpid()), 10)
	cfg.Days[day] = cfg.Days["Monday"]
	h := routes(pool, cfg, db.New(pool).CheckDatabase)
	post := func(f url.Values, status int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "/workout", strings.NewReader(f.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%v: %d %s", f, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	load := func() screen {
		t.Helper()
		s := screen{Routine: cfg, Day: day}
		if err := s.load(ctx, pool); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if n := len(load().Cards); n != 4 {
		t.Fatal(n)
	}
	// The first set starts the workout. Remove it so the rest covers a workout with no sets.
	post(url.Values{"day": {day}, "key": {"back_squat_main"}, "weight": {"200"}, "amount": {"5"}}, 200)
	first := load()
	id := strconv.FormatInt(first.Session.ID, 10)
	form := func(i int, op, w, n string) url.Values {
		c := load().Cards[i]
		return url.Values{"workout": {id}, "exercise": {strconv.FormatInt(c.ID, 10)}, "token": {c.RequestID}, "op": {op}, "weight": {w}, "amount": {n}}
	}
	undo := form(0, "delete", "", "")
	undo.Set("set", strconv.FormatInt(first.Cards[0].Sets[0].ID, 10))
	post(undo, 200)
	second := form(1, "work", "40", "8")
	post(form(0, "weight", "205", ""), 200)
	top := form(0, "top", "225", "3")
	post(top, 200)
	post(top, 409) // Simulate a lost response followed by retry.
	post(second, 200)
	c := load().Cards[0]
	if len(c.Sets) != 1 || !c.Sets[0].IsTop || *c.WorkingLb != 205 {
		t.Fatal("top set changed default")
	}
	quick := form(0, "", "205", "5")
	quick.Del("op")
	if body := post(quick, 200); !strings.Contains(body, "205 lb × 5") {
		t.Fatal(body)
	}
	post(form(0, "work", "210", "0"), 422)
	if *load().Cards[0].WorkingLb != 205 {
		t.Fatal("failed write changed weight")
	}
	post(form(0, "work", "210", "4"), 200)
	c = load().Cards[0]
	if *c.Sets[1].WeightLb != 205 || *c.Sets[2].WeightLb != 210 {
		t.Fatal("weight changed retroactively")
	}
	edit := form(0, "edit", "200", "6")
	edit.Set("set", strconv.FormatInt(c.Sets[1].ID, 10))
	post(edit, 200)
	if load().Cards[0].Sets[1].Amount != 6 {
		t.Fatal("edit failed")
	}
	edit.Set("op", "delete")
	edit.Set("token", load().Cards[0].RequestID)
	post(edit, 200)
	post(form(0, "work", "210", "5"), 200)
	add := url.Values{"op": {"add"}, "workout": {id}, "key": {"side_plank"}}
	post(add, 303)
	post(add, 303)
	post(form(4, "work", "0", "25"), 200)
	delete(cfg.Exercises, "back_squat_main")
	cfg.Days[day] = cfg.Days["Friday"]
	other := day + "-other"
	cfg.Days[other] = cfg.Days["Thursday"]
	post(url.Values{"day": {other}, "key": {cfg.Days[other][0]}, "weight": {"50"}, "amount": {"5"}}, 200)
	s := load()
	if len(s.Cards) != 5 || len(s.Cards[0].Sets) != 3 || s.Cards[0].Plan.Name != first.Cards[0].Plan.Name || s.Cards[4].Plan.Unit != "seconds_per_side" || *s.Cards[4].Sets[0].WeightLb != 0 {
		t.Fatal("resume or snapshot failed")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?day="+day, nil))
	if !strings.Contains(w.Body.String(), "25s") || !strings.Contains(w.Body.String(), "225 lb × 3") {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(w.Body.String(), "<h2>"+other+" ·") {
		t.Fatal("viewing a routine changed the current workout")
	}
}
