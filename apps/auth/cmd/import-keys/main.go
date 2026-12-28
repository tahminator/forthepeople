package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/repository/postgres"
	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/catalog"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/secret"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	app := flag.String("app", "", "App whose current SECRET_KEY is read from stdin")
	generate := flag.Bool("generate", false, "Give a brand-new app with no encrypted data a random key instead of reading one")
	flag.Parse()

	if *app == "" {
		flag.Usage()

		return errors.New("app is required")
	}

	if _, ok := catalog.Find(*app); !ok {
		return fmt.Errorf("%q is not an app; use one of the apps in internal/catalog", *app)
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()

	sealer, err := encryption.New([]byte(os.Getenv("SECRET_KEY")))
	if err != nil {
		return fmt.Errorf("auth's SECRET_KEY: %w", err)
	}

	keys := service.NewAppKeyService(service.AppKeyDeps{Keys: postgres.NewAppKeyRepository(pool), Sealer: sealer})

	if *generate {
		created, err := keys.Generate(ctx, *app)
		if err != nil {
			return err
		}

		if !created {
			return fmt.Errorf("auth already holds a key for %s; -generate never replaces one", *app)
		}

		fmt.Printf("auth generated a key for %s\n", *app)

		return nil
	}

	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return fmt.Errorf("read the key from stdin: %w", err)
	}

	if err := keys.Import(ctx, *app, secret.New(strings.TrimSpace(line))); err != nil {
		return err
	}

	fmt.Printf("auth holds %s's key\n", *app)

	return nil
}
