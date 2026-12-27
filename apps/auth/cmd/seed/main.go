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
	"github.com/tahminator/forthepeople/internal/errs"
)

type appList []string

func (a *appList) String() string {
	return strings.Join(*a, ",")
}

func (a *appList) Set(value string) error {
	*a = append(*a, value)

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	email := flag.String("email", "", "Google account email")
	admin := flag.Bool("admin", false, "Make them a global admin")
	appAdmin := flag.Bool("app-admin", false, "Make them an admin of every app given with -app")

	var apps appList
	flag.Var(&apps, "app", "App to give them access to; repeat for more")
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

	members := postgres.NewMemberRepository(pool)

	member, err := members.FindByEmail(ctx, *email)
	if errors.Is(err, errs.ErrNotFound) {
		created, createErr := members.Create(ctx, *email, *admin)
		if createErr != nil {
			return fmt.Errorf("create user: %w", createErr)
		}

		member = domain.Member{User: created}
	} else if err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	if *admin && !member.IsAdmin {
		if _, err := members.Update(ctx, member.ID, member.Email, true); err != nil {
			return fmt.Errorf("grant global admin: %w", err)
		}
	}

	for _, app := range apps {
		if err := members.SetAccess(ctx, member.ID, domain.Access{App: app, IsAdmin: *appAdmin}); err != nil {
			return fmt.Errorf("give access to %s: %w", app, err)
		}
	}

	fmt.Printf("allowed %s (global admin: %t, apps: %s)\n", member.Email, *admin || member.IsAdmin, apps.String())

	return nil
}
