package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/edbrown23/workout-buddy/internal/backup"
	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

//go:generate sqlc generate
//go:embed web migrations/*.sql
var assets embed.FS

func databaseURL() string {
	if override := os.Getenv("DATABASE_URL"); override != "" {
		return override
	}
	return "postgres://postgres@localhost:5432/workout_buddy"
}

func connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("set DATABASE_URL to a PostgreSQL connection string")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, errors.New("invalid DATABASE_URL: check the PostgreSQL connection string")
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.New("cannot connect to PostgreSQL: check the database, PGPASSWORD or .pgpass, and DATABASE_URL override")
	}
	return pool, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	files, err := fs.Sub(assets, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, files)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}

func routes(pool *pgxpool.Pool, cfg routine.Config, check func(context.Context) (int32, error)) http.Handler {
	return appRoutes(pool, cfg, check, nil)
}
func appRoutes(pool *pgxpool.Pool, cfg routine.Config, check func(context.Context) (int32, error), worker *backup.Worker) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /backup/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, worker.Status())
	})
	views := template.Must(template.New("index.html").Funcs(template.FuncMap{"workbookURL": worker.WorkbookURL, "indexNumber": func(i int) int { return i + 1 }}).ParseFS(assets, "web/*.html"))
	assetRoutes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		if n, err := check(ctx); err != nil || n != 1 {
			http.Error(w, "PostgreSQL unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\n"))
	})
	historyRoutes(mux, pool, views)
	mux.HandleFunc("POST /workout", workoutHandler(pool, cfg, views))
	pages := map[string]string{"/": "Workout", "/history": "History", "/progress": "Progress"}
	for path, title := range pages {
		pattern := path
		if path == "/" {
			pattern = "/{$}"
		}
		mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, r *http.Request) {
			name := "index.html"
			if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
				name = "screen"
			}
			w.Header().Set("Vary", "HX-Request, HX-History-Restore-Request")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			data := screen{Title: title, Routine: cfg, Today: time.Now().Weekday().String()}
			if title == "Progress" && pool != nil {
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				if err := data.Progress.load(ctx, db.New(pool), r.URL.Query().Get("lift"), r.URL.Query().Get("view")); err != nil {
					pageError(w, r, "Progress unavailable. Reload to retry.", 503)
					return
				}
			}
			if title == "History" && pool != nil {
				if err := data.History.load(r, pool); err != nil {
					historyError(w, r, err)
					return
				}
			}
			if title == "Workout" && pool != nil {
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				data.Day = r.URL.Query().Get("day")
				err := data.load(ctx, pool)
				if errors.Is(err, invalid) {
					pageError(w, r, "Routine not found.", 404)
					return
				}
				if err != nil {
					pageError(w, r, "Workout unavailable. Reload to retry.", 503)
					return
				}
			}
			if err := views.ExecuteTemplate(w, name, data); err != nil {
				log.Print("could not render page")
			}
		})
	}
	return mux
}

func run() error {
	path := os.Getenv("ROUTINE_PATH")
	if path == "" {
		path = "routine.yaml"
	}
	cfg, err := routine.Load(path)
	if err != nil {
		return fmt.Errorf("load routine: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := connect(ctx, databaseURL())
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = migrate(ctx, pool); err != nil {
		return errors.New("database migration failed: check schema permissions and migration history")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	workerCtx, stop := context.WithCancel(context.Background())
	defer stop()
	worker := backup.New(workerCtx, pool, os.Getenv("SHEETS_CONFIG"))
	go worker.Run(workerCtx)
	server := http.Server{Addr: addr, Handler: appRoutes(pool, cfg, db.New(pool).CheckDatabase, worker), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Listening on %s", addr)
	return server.ListenAndServe()
}
func loadEnv() error {
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		return errors.New("cannot load .env: check permissions and syntax")
	}
	return nil
}

func main() {
	if err := loadEnv(); err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 3 && os.Args[1] == "setup-sheets" {
		if err := backup.Setup(os.Args[2], os.Getenv("SHEETS_CONFIG")); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 {
		if os.Args[1] != "import-history" {
			log.Fatal("unknown command")
		}
		if err := importHistory(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
