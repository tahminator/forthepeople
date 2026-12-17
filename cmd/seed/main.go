package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/internal/users"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	email := flag.String("email", "", "Google account email to allow")
	admin := flag.Bool("admin", false, "Grant admin access")

	flag.Parse()

	if *email == "" {
		flag.Usage()

		return errors.New("email is required")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	defer pool.Close()

	allowList := users.NewUserRepository(pool)

	user, err := allowList.Upsert(ctx, *email)
	if err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}

	if !*admin {
		fmt.Printf("allowed %s\n", user.Email)

		return nil
	}

	if _, err := allowList.Update(ctx, user.ID, users.Update{Email: user.Email, IsAdmin: true}); err != nil {
		return fmt.Errorf("grant admin: %w", err)
	}

	fmt.Printf("allowed %s as an admin\n", user.Email)

	return nil
}
