package main

import (
	"context"
	"crypto/rand"
	"errors"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type historyPage struct {
	Sessions     []db.HistoryPageRow
	Older, Newer int
}

func (h *historyPage) load(r *http.Request, pool *pgxpool.Pool) error {
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > math.MaxInt32/10 {
			return invalid
		}
		page = n
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := db.New(pool).HistoryPage(ctx, int32((page-1)*10))
	if err != nil {
		return err
	}
	if len(rows) > 10 {
		h.Older = page + 1
		rows = rows[:10]
	}
	h.Sessions = rows
	h.Newer = page - 1
	return nil
}

type recentLift struct {
	Date string
	Card card
}

func historyError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, invalid):
		pageError(w, r, "Check the submitted fields.", 422)
	case errors.Is(err, pgx.ErrNoRows):
		pageError(w, r, "Session changed or unavailable. Reload history.", 409)
	default:
		pageError(w, r, "History unavailable. Reload to verify your changes.", 503)
	}
}

func historyRoutes(mux *http.ServeMux, pool *pgxpool.Pool, views *template.Template) {
	for pattern, name := range map[string]string{"GET /history/session/{id}": "session", "GET /history/lift/{key}": "recent", "POST /history/edit": "historicalCard"} {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
			if r.Method == "POST" {
				opts = pgx.TxOptions{}
				r.Body = http.MaxBytesReader(w, r.Body, 65536)
				if r.ParseForm() != nil {
					historyError(w, r, invalid)
					return
				}
			}
			var result any
			err := pgx.BeginTxFunc(ctx, pool, opts, func(tx pgx.Tx) error {
				q := db.New(tx)
				var err error
				switch name {
				case "session":
					id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
					if parseErr != nil {
						return invalid
					}
					result, err = historySession(ctx, q, id)
				case "recent":
					result, err = recentHistory(ctx, q, r.PathValue("key"))
				case "historicalCard":
					result, err = correctHistory(ctx, q, r.PostForm)
				}
				return err
			})
			if err != nil {
				historyError(w, r, err)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if err := views.ExecuteTemplate(w, name, result); err != nil {
				return
			}
		})
	}
}

func historySession(ctx context.Context, q *db.Queries, id int64) ([]card, error) {
	if _, err := q.CompletedWorkout(ctx, id); err != nil {
		return nil, err
	}
	entries, err := q.ListExercises(ctx, id)
	if err != nil {
		return nil, err
	}
	var cards []card
	for _, entry := range entries {
		c, err := storedCard(ctx, q, entry)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func recentHistory(ctx context.Context, q *db.Queries, key string) ([]recentLift, error) {
	rows, err := q.RecentLifts(ctx, key)
	if err != nil {
		return nil, err
	}
	var recent []recentLift
	for _, row := range rows {
		c, err := storedCard(ctx, q, row.ExerciseLog)
		if err != nil {
			return nil, err
		}
		recent = append(recent, recentLift{row.WorkoutDate.Time.Format("Jan 2, 2006"), c})
	}
	return recent, nil
}

// Serialize corrections with the revision bump. No changes to the date or to
// already-started sessions, which own their working weight snapshots.
func correctHistory(ctx context.Context, q *db.Queries, f url.Values) (card, error) {
	workout, err := strconv.ParseInt(f.Get("workout"), 10, 64)
	if err != nil {
		return card{}, invalid
	}
	id, err := strconv.ParseInt(f.Get("exercise"), 10, 64)
	if err != nil {
		return card{}, invalid
	}
	if _, err = q.ReviseCompleted(ctx, workout); err != nil {
		return card{}, err
	}
	e, err := q.ClaimCard(ctx, db.ClaimCardParams{ID: id, WorkoutID: workout, Token: f.Get("token"), NextToken: rand.Text()})
	if err != nil {
		return card{}, err
	}
	if e.State != "done" {
		return card{}, invalid
	}
	switch f.Get("op") {
	case "edit":
		err = changeSet(ctx, q, &e, f)
	case "summary":
		fields, parseErr := summaryFields(e.ID, f)
		if parseErr != nil {
			return card{}, parseErr
		}
		if fields.NextLb == nil && e.NextLb != nil {
			return card{}, invalid
		}
		e, err = q.SaveSummary(ctx, fields)
	default:
		return card{}, invalid
	}
	if err != nil {
		return card{}, err
	}
	return storedCard(ctx, q, e)
}
