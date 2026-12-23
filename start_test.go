package main

import (
	"crypto/rand"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestStartOnFirstSet(t *testing.T) {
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
	cfg.Days[day] = cfg.Days["Monday"]
	h := routes(pool, cfg, db.New(pool).CheckDatabase)
	get := func(path string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	post := func(f url.Values) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/workout", strings.NewReader(f.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	workouts := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM workouts WHERE routine_day=$1", day).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	load := func() screen {
		t.Helper()
		s := screen{Routine: cfg, Day: day}
		if err := s.load(ctx, pool); err != nil {
			t.Fatal(err)
		}
		return s
	}

	page := get("/?day="+day, 200)
	if !strings.Contains(page, "Not started") || !strings.Contains(page, "Back Squat") {
		t.Fatal(page)
	}
	for _, action := range []string{`value="weight"`, `value="skip"`, `value="add"`, `value="end"`} {
		if strings.Contains(page, action) {
			t.Fatalf("preview offers %s", action)
		}
	}
	get("/?day=Nonesuch", 404)

	key := cfg.Days[day][1]
	first := url.Values{"day": {day}, "key": {key}, "weight": {"95"}, "amount": {"6"}}
	for name, value := range map[string]string{"amount": "0", "weight": "-1", "key": "side_plank_missing", "op": "skip"} {
		bad := url.Values{}
		for k, v := range first {
			bad[k] = v
		}
		bad.Set(name, value)
		if w := post(bad); w.Code != 422 {
			t.Fatalf("%s=%s: %d", name, value, w.Code)
		}
	}
	if n := workouts(); n != 0 {
		t.Fatalf("previews or failed saves created %d workouts", n)
	}

	// Two taps race before the first response arrives.
	var wg sync.WaitGroup
	replies := make([]*httptest.ResponseRecorder, 2)
	for i := range replies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			replies[i] = post(first)
		}()
	}
	wg.Wait()
	if replies[0].Code != 200 {
		replies[0], replies[1] = replies[1], replies[0]
	}
	if replies[0].Code != 200 || replies[1].Code != 409 || replies[0].Header().Get("HX-Retarget") != "#screen" {
		t.Fatal(replies[0].Code, replies[1].Code, replies[0].Header())
	}
	body := replies[0].Body.String()
	if _, card, ok := strings.Cut(body, `id="lift-`+key+`"`); !ok || !strings.HasPrefix(strings.TrimSpace(card[strings.Index(card, ">")+1:]), "<details open>") || strings.Count(body, "<details open>") != 1 {
		t.Fatal("tapped exercise is not the open one")
	}
	s := load()
	date := time.Now().Format(time.DateOnly)
	if workouts() != 1 || len(s.Cards) != len(cfg.Days[day]) || len(s.Cards[1].Sets) != 1 || *s.Cards[1].WorkingLb != 95 || s.Session.WorkoutDate.Time.Format(time.DateOnly) != date {
		t.Fatalf("incorrect first set: %+v", s.Session)
	}

	// Later sets keep the original date. A workout emptied of sets starts over.
	if _, err := pool.Exec(ctx, "UPDATE workouts SET workout_date=workout_date-1 WHERE id=$1", s.Session.ID); err != nil {
		t.Fatal(err)
	}
	form := func(op string) url.Values {
		c := load().Cards[1]
		f := url.Values{"workout": {strconv.FormatInt(c.WorkoutID, 10)}, "exercise": {strconv.FormatInt(c.ID, 10)}, "token": {c.RequestID}, "op": {op}, "weight": {"95"}, "amount": {"6"}}
		if len(c.Sets) > 0 {
			f.Set("set", strconv.FormatInt(c.Sets[0].ID, 10))
		}
		return f
	}
	for _, step := range []struct {
		op    string
		today bool
	}{{"work", false}, {"delete", false}, {"delete", false}, {"weight", false}, {"top", true}} {
		if w := post(form(step.op)); w.Code != 200 {
			t.Fatal(step.op, w.Code, w.Body.String())
		}
		if got := load().Session.WorkoutDate.Time.Format(time.DateOnly) == date; got != step.today {
			t.Fatalf("after %s: dated today = %v", step.op, got)
		}
	}
}

func TestDropEmptyWorkouts(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URL")
	if uri == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := t.Context()
	conf, err := pgxpool.ParseConfig(uri)
	if err != nil {
		t.Fatal(err)
	}
	schema := "drop_" + strings.ToLower(rand.Text())
	conf.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE SCHEMA " + schema)
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	files, err := fs.Sub(assets, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(ctx, 6); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO workouts(id,routine_day,workout_date,completed_at) VALUES
	  (1,'empty','2026-01-01',NULL),(2,'logged','2026-01-01',NULL),(3,'skipped','2026-01-01',now())`)
	exec(`INSERT INTO exercise_logs(id,workout_id,exercise_key,prescription,request_id)
	  SELECT id,id,'squat','{}','t' FROM workouts`)
	exec(`INSERT INTO workout_sets(exercise_id,position_no,is_top,amount) VALUES (2,1,false,5)`)
	if _, err = provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
	var left string
	if err := pool.QueryRow(ctx, "SELECT string_agg(w.routine_day,',' ORDER BY w.id) FROM workouts w JOIN exercise_logs e ON e.workout_id=w.id").Scan(&left); err != nil || left != "logged,skipped" {
		t.Fatal(left, err)
	}
}
