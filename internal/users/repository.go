package users

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type UserRepository struct {
	db pgkit.DB
}

func NewUserRepository(db pgkit.DB) *UserRepository {
	return &UserRepository{db: db}
}

const findUserByEmail = `
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at
FROM users AS u
WHERE lower(u.email) = lower($1);
`

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	return r.findOne(ctx, findUserByEmail, email)
}

const findUserByID = `
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at
FROM users AS u
WHERE u.id = $1;
`

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (User, error) {
	return r.findOne(ctx, findUserByID, id)
}

const upsertUser = `
INSERT INTO users (email)
VALUES ($1)
ON CONFLICT ((lower(email))) DO UPDATE
SET email = EXCLUDED.email
RETURNING
    id,
    email,
    google_sub,
    name,
    is_admin,
    terms_accepted_at,
    created_at;
`

func (r *UserRepository) Upsert(ctx context.Context, email string) (User, error) {
	return r.findOne(ctx, upsertUser, email)
}

const setUserGoogleSub = `
UPDATE users
SET google_sub = $2,
    name       = COALESCE($3, name)
WHERE id = $1;
`

func (r *UserRepository) SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	tag, err := r.db.Exec(ctx, setUserGoogleSub, id, googleSub, name)
	if err != nil {
		return fmt.Errorf("set google sub: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const setUserAdmin = `
UPDATE users
SET is_admin = $2
WHERE id = $1;
`

func (r *UserRepository) SetAdmin(ctx context.Context, id uuid.UUID, isAdmin bool) error {
	tag, err := r.db.Exec(ctx, setUserAdmin, id, isAdmin)
	if err != nil {
		return fmt.Errorf("set admin: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const countUsers = `
SELECT COUNT(*) AS count
FROM users;
`

func (r *UserRepository) Count(ctx context.Context) (int, error) {
	return pgkit.Count(ctx, r.db, countUsers)
}

const countAdmins = `
SELECT COUNT(*) AS count
FROM users AS u
WHERE u.is_admin;
`

func (r *UserRepository) CountAdmins(ctx context.Context) (int, error) {
	return pgkit.Count(ctx, r.db, countAdmins)
}

const deleteUser = `
WITH deleted_rate_limits AS (
    DELETE FROM rate_limits AS r
    WHERE r.key = $1::uuid::text
),
deleted_clients AS (
    DELETE FROM oauth_clients AS oc
    WHERE oc.id IN (SELECT g.client_id FROM oauth_grants AS g WHERE g.user_id = $1::uuid)
      AND NOT EXISTS (
          SELECT 1
          FROM oauth_grants AS g
          WHERE g.client_id = oc.id
            AND g.user_id <> $1::uuid
      )
      AND NOT EXISTS (
          SELECT 1
          FROM oauth_authorizations AS a
          WHERE a.client_id = oc.id
            AND a.user_id IS DISTINCT FROM $1::uuid
      )
),
deleted_user AS (
    DELETE FROM users AS u
    WHERE u.id = $1::uuid
    RETURNING u.id
)
SELECT COUNT(*) AS count
FROM deleted_user;
`

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	deleted, err := pgkit.Count(ctx, r.db, deleteUser, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	if deleted == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const acceptUserTerms = `
UPDATE users
SET terms_accepted_at = now()
WHERE id = $1
RETURNING
    id,
    email,
    google_sub,
    name,
    is_admin,
    terms_accepted_at,
    created_at;
`

func (r *UserRepository) AcceptTerms(ctx context.Context, id uuid.UUID) (User, error) {
	return r.findOne(ctx, acceptUserTerms, id)
}

func (r *UserRepository) findOne(ctx context.Context, query string, args ...any) (User, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return User{}, fmt.Errorf("query user: %w", err)
	}

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		return User{}, pgkit.NotFound(err)
	}

	return user, nil
}
