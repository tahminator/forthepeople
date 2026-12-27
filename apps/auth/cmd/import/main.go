package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/auth/internal/service"
)

type sources []string

func (s *sources) String() string {
	return strings.Join(*s, ",")
}

func (s *sources) Set(value string) error {
	*s = append(*s, value)

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	var from sources
	flag.Var(&from, "from", "app=postgres://... for each app database to import; repeat for more")
	dryRun := flag.Bool("dry-run", false, "Print what would change without writing")
	flag.Parse()

	if len(from) == 0 {
		flag.Usage()

		return errors.New("at least one -from is required")
	}

	ctx := context.Background()

	var people []domain.ImportedUser
	for _, source := range from {
		app, databaseURL, ok := strings.Cut(source, "=")
		if !ok || app == "" || databaseURL == "" {
			return fmt.Errorf("-from %q must look like app=postgres://host/database", source)
		}

		read, err := readApp(ctx, app, databaseURL)
		if err != nil {
			return err
		}

		people = append(people, read...)
	}

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("connect to auth: %w", err)
	}
	defer pool.Close()

	report, err := service.NewImporter(postgres.NewMemberRepository(pool), *dryRun).Import(ctx, people)
	for _, line := range report {
		fmt.Println(line)
	}

	return err
}

func readApp(ctx context.Context, app, databaseURL string) ([]domain.ImportedUser, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", app, err)
	}
	defer pool.Close()

	list, err := postgres.ReadAppUsers(ctx, pool, app)
	if err != nil {
		return nil, fmt.Errorf("read %s users: %w", app, err)
	}

	return list, nil
}
