package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/edbrown23/workout-buddy/internal/historyimport"
	"github.com/edbrown23/workout-buddy/internal/routine"
)

func importHistory(args []string) error {
	flags := flag.NewFlagSet("import-history", flag.ContinueOnError)
	dir := flags.String("dir", "", "private directory containing the two CSV exports")
	apply := flags.Bool("apply", false, "apply reviewed records in one transaction")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *dir == "" || flags.NArg() != 0 {
		return errors.New("use import-history -dir PATH")
	}
	path := os.Getenv("ROUTINE_PATH")
	if path == "" {
		path = "routine.yaml"
	}
	cfg, err := routine.Load(path)
	if err != nil {
		return err
	}
	p, err := historyimport.Read(*dir, cfg)
	if err != nil {
		return err
	}
	fmt.Println(p.Summary())
	for _, msg := range p.Issues {
		fmt.Println(msg)
	}
	if !*apply {
		fmt.Println("Preview only. No database connection.")
		return nil
	}
	if len(p.Issues) > 0 || len(p.Entries) == 0 {
		return errors.New("resolve all exceptions before applying")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := connect(ctx, databaseURL())
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = migrate(ctx, pool); err != nil {
		return errors.New("migration failed")
	}
	if err := historyimport.Apply(ctx, pool, p); err != nil {
		return err
	}
	fmt.Println("Import committed. Matching sessions were left unchanged.")
	return nil
}
