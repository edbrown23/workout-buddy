package backup

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Worker struct {
	pool    *pgxpool.Pool
	id      string
	remote  client
	mu      sync.RWMutex
	last    time.Time
	message string
}

func (w *Worker) WorkbookURL() string {
	if w == nil || w.id == "" {
		return ""
	}
	return "https://docs.google.com/spreadsheets/d/" + w.id + "/edit"
}

func (w *Worker) Status() string {
	if w == nil {
		return "Sheets backup off"
	}
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.last.IsZero() {
		return w.message
	}
	stamp := w.last.Local().Format("Jan 2, 2006 · 3:04 PM MST")
	if w.message == "Sheets backup enabled" {
		return "Google Sheets · Last sync " + stamp
	}
	return fmt.Sprintf("%s · Last sync %s", w.message, stamp)
}

func (w *Worker) state(msg string, last time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.message = msg
	if !last.IsZero() {
		w.last = last
	}
}

func (w *Worker) Run(ctx context.Context) {
	if w == nil || w.pool == nil {
		return
	}
	delay := 30 * time.Second
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 45*time.Second)
		err := w.sync(attempt)
		cancel()
		if err != nil {
			w.state("Sheets backup failed · retrying", time.Time{})
			log.Print("Sheets backup failed. Check authorization, backup tabs and connectivity.")
			delay = min(delay*2, 5*time.Minute)
		} else {
			delay = 30 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func (w *Worker) sync(ctx context.Context) error {
	var version string
	var dirty bool
	var rows []db.BackupRowsRow
	// Capture exactly the revisions being exported. Release the connection before
	// calling Google so that an outage can't stall workout writes.
	err := pgx.BeginTxFunc(ctx, w.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(tx pgx.Tx) error {
		q := db.New(tx)
		saved, err := q.BackupState(ctx, w.id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		version, err = q.BackupVersion(ctx)
		if err != nil {
			return err
		}
		// Never replace an existing backup with a newly initialized empty database.
		if version == "" && !saved.SyncedAt.Valid {
			w.state("Sheets ready · waiting for a finished workout", time.Time{})
			return nil
		}
		dirty = saved.SyncedVersion == nil || *saved.SyncedVersion != version
		if !dirty {
			w.state("Sheets backup enabled", saved.SyncedAt.Time)
			return nil
		}
		w.state("Sheets backup pending", saved.SyncedAt.Time)
		rows, err = q.BackupRows(ctx)
		if err != nil {
			return err
		}
		return q.BeginBackup(ctx, w.id)
	})
	if err != nil || !dirty {
		return err
	}
	tabs, err := tables(rows)
	if err != nil {
		return err
	}
	if err = w.remote.write(ctx, w.id, tabs); err != nil {
		return err
	}
	q := db.New(w.pool)
	if err = q.FinishBackup(ctx, db.FinishBackupParams{Workbook: w.id, SyncedVersion: &version}); err != nil {
		return err
	}
	w.state("Sheets backup enabled", time.Now())
	return nil
}
