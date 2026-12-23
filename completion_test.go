package main

import (
	"crypto/rand"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
)

func TestCompletion(t *testing.T) {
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
	cfg, err := routine.Load("routine.yaml")
	if err != nil {
		t.Fatal(err)
	}
	day := rand.Text()
	keys := []string{"back_squat_main", "back_squat_easy", "side_plank", "walking_lunge"}
	for _, k := range keys {
		cfg.Exercises[day+k] = cfg.Exercises[k]
		cfg.Days[day] = append(cfg.Days[day], day+k)
	}
	h := routes(pool, cfg, db.New(pool).CheckDatabase)
	load := func() screen {
		s := screen{Routine: cfg, Day: day}
		if err := s.load(ctx, pool); err != nil {
			t.Fatal(err)
		}
		return s
	}
	post := func(i int, op string, extra url.Values, want int) {
		t.Helper()
		if extra == nil {
			extra = url.Values{}
		}
		extra.Set("op", op)
		s := load()
		if s.Session.ID == 0 {
			extra.Set("day", day)
			extra.Set("key", s.Cards[i].ExerciseKey)
		} else {
			extra.Set("workout", strconv.FormatInt(s.Session.ID, 10))
			if i >= 0 {
				c := s.Cards[i]
				extra.Set("exercise", strconv.FormatInt(c.ID, 10))
				extra.Set("token", c.RequestID)
			}
		}
		r := httptest.NewRequest("POST", "/workout", strings.NewReader(extra.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", op, w.Code, w.Body.String())
		}
	}
	end := func(code int) { post(-1, "end", url.Values{"skip_remaining": {"on"}}, code) }
	post(0, "finish", url.Values{"next": {"100"}}, 422)
	post(0, "work", url.Values{"weight": {"205"}, "amount": {"5"}}, 303)
	post(0, "top", url.Values{"weight": {"225"}, "amount": {"3"}}, 303)
	end(422)
	post(0, "skip", nil, 422)
	post(0, "finish", url.Values{"next": {"207.5"}, "notes": {"smooth"}, "rir": {"0"}}, 303)
	post(0, "work", url.Values{"weight": {"100"}, "amount": {"5"}}, 422)
	post(0, "reopen", nil, 303)
	c := load().Cards[0]
	if c.Notes != "smooth" || *c.Rir != 0 || *c.WorkingLb != 205 {
		t.Fatal("reopen lost summary")
	}
	post(0, "finish", url.Values{"next": {"207.5"}, "notes": {"smooth"}, "rir": {"0"}}, 303)
	post(2, "work", url.Values{"weight": {"0"}, "amount": {"25"}}, 303)
	post(2, "finish", url.Values{"next": {"0"}}, 303)
	post(-1, "end", nil, 422)
	end(303)
	s := load()
	if *s.Cards[0].WorkingLb != 207.5 || s.Cards[1].WorkingLb != nil || *s.Cards[2].WorkingLb != 0 || s.Cards[2].Previous.Rir != nil {
		t.Fatal("incorrect next weight or missing RIR")
	}
	if prev := s.Cards[0].Previous; prev.Notes != "smooth" || len(prev.Sets) != 2 || *prev.Rir != 0 {
		t.Fatal("previous session lost")
	}
	post(0, "skip", nil, 422)
	post(1, "work", url.Values{"weight": {"95"}, "amount": {"5"}}, 303)
	post(1, "finish", url.Values{"next": {"95"}}, 303)
	post(0, "skip", nil, 303)
	end(303)
	if *load().Cards[0].WorkingLb != 207.5 {
		t.Fatal("skip erased decision")
	}
	post(0, "work", url.Values{"weight": {"180"}, "amount": {"5"}}, 303)
	old := load().Session.ID
	post(0, "finish", url.Values{"next": {"180"}}, 303)
	end(303)
	if _, err := pool.Exec(ctx, "UPDATE workouts SET workout_date=workout_date-7 WHERE id=$1", old); err != nil {
		t.Fatal(err)
	}
	if *load().Cards[0].WorkingLb != 207.5 {
		t.Fatal("backdated decision overrode current weight")
	}
}
