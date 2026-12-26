package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/lindblombr/labview/internal/persistence"
)

func main() {
	os.Exit(run(os.Args, os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, "usage: labview <sqlite-path>")
		return 2
	}
	store, err := persistence.OpenSQLite(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.Migrate(ctx); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	entities, err := store.ListEntities(ctx)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "entities: %d\n", len(entities))
	return 0
}
