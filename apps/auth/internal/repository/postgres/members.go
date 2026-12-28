package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/pgkit"
	"github.com/tahminator/forthepeople/internal/users"
)

const duplicateEmail = "a user with this email already exists"

type MemberRepository struct {
	pool  *pgxpool.Pool
	users *users.UserRepository
}

func NewMemberRepository(pool *pgxpool.Pool) *MemberRepository {
	return &MemberRepository{pool: pool, users: users.NewUserRepository(pool)}
}

type accessRow struct {
	UserID uuid.UUID `db:"user_id"`
	domain.Access
}

const findMember = `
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

func (r *MemberRepository) Find(ctx context.Context, id uuid.UUID) (domain.Member, error) {
	return r.findOne(ctx, findMember, id)
}

const findMemberByEmail = `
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

func (r *MemberRepository) FindByEmail(ctx context.Context, email string) (domain.Member, error) {
	return r.findOne(ctx, findMemberByEmail, email)
}

const listMembers = `
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at
FROM users AS u
WHERE $1::text[] IS NULL
   OR EXISTS (
       SELECT 1
       FROM app_access AS a
       WHERE a.user_id = u.id
         AND a.app = ANY($1::text[])
   )
ORDER BY lower(u.email), u.id
LIMIT $2
OFFSET $3;
`

const countMembers = `
SELECT COUNT(*) AS count
FROM users AS u
WHERE $1::text[] IS NULL
   OR EXISTS (
       SELECT 1
       FROM app_access AS a
       WHERE a.user_id = u.id
         AND a.app = ANY($1::text[])
   );
`

func (r *MemberRepository) List(ctx context.Context, apps []string, limit, offset int) ([]domain.Member, int, error) {
	rows, err := r.pool.Query(ctx, listMembers, apps, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query members: %w", err)
	}

	list, err := pgx.CollectRows(rows, pgx.RowToStructByName[users.User])
	if err != nil {
		return nil, 0, fmt.Errorf("collect members: %w", err)
	}

	members, err := r.withAccess(ctx, list)
	if err != nil {
		return nil, 0, err
	}

	total, err := pgkit.Count(ctx, r.pool, countMembers, apps)
	if err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

const createMember = `
INSERT INTO users (
    email,
    is_admin
)
VALUES ($1, $2)
RETURNING
    id,
    email,
    google_sub,
    name,
    is_admin,
    terms_accepted_at,
    created_at;
`

func (r *MemberRepository) Create(ctx context.Context, email string, isAdmin bool) (users.User, error) {
	return writeUser(ctx, r.pool, createMember, email, isAdmin)
}

const updateMember = `
UPDATE users
SET email    = $2,
    is_admin = $3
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

func (r *MemberRepository) Update(ctx context.Context, id uuid.UUID, email string, isAdmin bool) (users.User, error) {
	return writeUser(ctx, r.pool, updateMember, id, email, isAdmin)
}

func (r *MemberRepository) Remove(ctx context.Context, id uuid.UUID, events []domain.Event) ([]domain.Event, error) {
	var created []domain.Event

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error

		created, err = createEvents(ctx, tx, events)
		if err != nil {
			return err
		}

		return users.NewUserRepository(tx).Delete(ctx, id)
	})

	return created, err
}

func (r *MemberRepository) Apply(ctx context.Context, change domain.AccessChange) ([]domain.Event, error) {
	var created []domain.Event

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if change.Account != nil {
			if _, err := writeUser(ctx, tx, updateMember, change.UserID, change.Account.Email, change.Account.IsAdmin); err != nil {
				return err
			}
		}

		for _, app := range change.Removed {
			if _, err := tx.Exec(ctx, removeAccess, change.UserID, app); err != nil {
				return fmt.Errorf("remove access: %w", err)
			}
		}

		for _, access := range change.Granted {
			if _, err := tx.Exec(ctx, setAccess, change.UserID, access.App, access.IsAdmin); err != nil {
				return fmt.Errorf("set access: %w", err)
			}
		}

		var err error
		created, err = createEvents(ctx, tx, change.Events)

		return err
	})

	return created, err
}

func (r *MemberRepository) CountAdmins(ctx context.Context) (int, error) {
	return r.users.CountAdmins(ctx)
}

const setAccess = `
INSERT INTO app_access (
    user_id,
    app,
    is_admin
)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, app) DO UPDATE
SET is_admin = EXCLUDED.is_admin;
`

func (r *MemberRepository) SetAccess(ctx context.Context, userID uuid.UUID, access domain.Access) error {
	_, err := r.pool.Exec(ctx, setAccess, userID, access.App, access.IsAdmin)
	if err != nil {
		return fmt.Errorf("set access: %w", err)
	}

	return nil
}

const addAccess = `
INSERT INTO app_access (
    user_id,
    app,
    is_admin
)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, app) DO NOTHING;
`

func (r *MemberRepository) AddAccess(ctx context.Context, userID uuid.UUID, access domain.Access) error {
	_, err := r.pool.Exec(ctx, addAccess, userID, access.App, access.IsAdmin)
	if err != nil {
		return fmt.Errorf("add access: %w", err)
	}

	return nil
}

const removeAccess = `
DELETE FROM app_access
WHERE user_id = $1
  AND app = $2;
`

func (r *MemberRepository) RemoveAccess(ctx context.Context, userID uuid.UUID, app string) error {
	_, err := r.pool.Exec(ctx, removeAccess, userID, app)
	if err != nil {
		return fmt.Errorf("remove access: %w", err)
	}

	return nil
}

const listAccess = `
SELECT
    a.user_id,
    a.app,
    a.is_admin
FROM app_access AS a
WHERE a.user_id = ANY($1::uuid[])
ORDER BY a.app;
`

func (r *MemberRepository) withAccess(ctx context.Context, list []users.User) ([]domain.Member, error) {
	ids := make([]uuid.UUID, 0, len(list))
	for _, user := range list {
		ids = append(ids, user.ID)
	}

	rows, err := r.pool.Query(ctx, listAccess, ids)
	if err != nil {
		return nil, fmt.Errorf("query access: %w", err)
	}

	access, err := pgx.CollectRows(rows, pgx.RowToStructByName[accessRow])
	if err != nil {
		return nil, fmt.Errorf("collect access: %w", err)
	}

	byUser := make(map[uuid.UUID][]domain.Access, len(list))
	for _, row := range access {
		byUser[row.UserID] = append(byUser[row.UserID], row.Access)
	}

	members := make([]domain.Member, 0, len(list))
	for _, user := range list {
		members = append(members, domain.Member{User: user, Access: append([]domain.Access{}, byUser[user.ID]...)})
	}

	return members, nil
}

func (r *MemberRepository) findOne(ctx context.Context, query string, args ...any) (domain.Member, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Member{}, fmt.Errorf("query member: %w", err)
	}

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[users.User])
	if err != nil {
		return domain.Member{}, pgkit.NotFound(err)
	}

	members, err := r.withAccess(ctx, []users.User{user})
	if err != nil {
		return domain.Member{}, err
	}

	return members[0], nil
}

func writeUser(ctx context.Context, db pgkit.DB, query string, args ...any) (users.User, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return users.User{}, pgkit.Conflict(fmt.Errorf("query user: %w", err), duplicateEmail)
	}

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[users.User])
	if err != nil {
		return users.User{}, pgkit.Conflict(pgkit.NotFound(err), duplicateEmail)
	}

	return user, nil
}

func (r *MemberRepository) SetIdentity(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	return r.users.SetGoogleSub(ctx, id, googleSub, name)
}
