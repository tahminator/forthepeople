package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

const duplicateAccount = "this account is already connected"

type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

const selectAccount = `
SELECT
    a.id,
    a.user_id,
    a.email,
    a.display_name,
    a.color,
    a.position,
    a.status,
    a.google_sub,
    a.google_hosted_domain,
    a.refresh_token_ciphertext,
    a.notify,
    a.notified_through,
    a.last_synced_at,
    a.last_error,
    a.created_at,
    COALESCE(u.default_account_id = a.id, false) AS is_default
FROM accounts AS a
JOIN users AS u ON u.id = a.user_id
`

const listAccounts = selectAccount + `
WHERE a.user_id = $1
ORDER BY a.position, a.created_at, a.id;
`

func (r *AccountRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.Account, error) {
	rows, err := r.pool.Query(ctx, listAccounts, userID)
	if err != nil {
		return nil, fmt.Errorf("query accounts: %w", err)
	}

	accounts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Account])
	if err != nil {
		return nil, fmt.Errorf("collect accounts: %w", err)
	}

	return accounts, nil
}

const findAccount = selectAccount + `
WHERE a.user_id = $1
  AND a.id = $2;
`

func (r *AccountRepository) Find(ctx context.Context, userID, id uuid.UUID) (domain.Account, error) {
	return r.findOne(ctx, findAccount, userID, id)
}

const findAccountByEmail = selectAccount + `
WHERE a.user_id = $1
  AND lower(a.email) = lower($2);
`

func (r *AccountRepository) FindByEmail(ctx context.Context, userID uuid.UUID, email string) (domain.Account, error) {
	return r.findOne(ctx, findAccountByEmail, userID, email)
}

const createAccount = `
INSERT INTO accounts (
    id,
    user_id,
    email,
    display_name,
    color,
    position,
    google_sub,
    google_hosted_domain,
    refresh_token_ciphertext
)
SELECT
    $1,
    $2,
    $3,
    $4,
    $5,
    COALESCE((
        SELECT max(p.position) + 1
        FROM accounts AS p
        WHERE p.user_id = $2
    ), 0),
    $6,
    $7,
    $8
WHERE (
    SELECT count(*)
    FROM accounts AS c
    WHERE c.user_id = $2
) < $9
RETURNING id;
`

const setDefaultAccountIfUnset = `
UPDATE users
SET default_account_id = $2
WHERE id = $1
  AND default_account_id IS NULL;
`

func (r *AccountRepository) Create(ctx context.Context, userID uuid.UUID, account domain.NewAccount, limit int) (domain.Account, error) {
	credentials := account.Credentials

	var id uuid.UUID

	err := r.pool.QueryRow(
		ctx,
		createAccount,
		account.ID,
		userID,
		account.Email,
		account.DisplayName,
		account.Color,
		credentials.GoogleSub,
		credentials.GoogleHostedDomain,
		credentials.RefreshTokenCiphertext,
		limit,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountLimit
	}

	if err != nil {
		return domain.Account{}, pgkit.Conflict(fmt.Errorf("create account: %w", err), duplicateAccount)
	}

	if _, err := r.pool.Exec(ctx, setDefaultAccountIfUnset, userID, id); err != nil {
		return domain.Account{}, fmt.Errorf("set default account: %w", err)
	}

	return r.Find(ctx, userID, id)
}

const updateAccount = `
UPDATE accounts
SET display_name = CASE WHEN $3::boolean THEN NULLIF($4, '') ELSE display_name END,
    color        = COALESCE($5, color),
    position     = COALESCE($6, position),
    notify       = COALESCE($7, notify)
WHERE user_id = $1
  AND id = $2;
`

func (r *AccountRepository) Update(ctx context.Context, userID, id uuid.UUID, update domain.AccountUpdate) (domain.Account, error) {
	tag, err := r.pool.Exec(
		ctx,
		updateAccount,
		userID,
		id,
		update.DisplayName != nil,
		update.DisplayName,
		update.Color,
		update.Position,
		update.Notify,
	)
	if err != nil {
		return domain.Account{}, fmt.Errorf("update account: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.Account{}, errs.ErrNotFound
	}

	return r.Find(ctx, userID, id)
}

const reorderAccounts = `
UPDATE accounts AS a
SET position = v.pos::integer - 1
FROM unnest($2::uuid[]) WITH ORDINALITY AS v(id, pos)
WHERE a.user_id = $1
  AND a.id = v.id;
`

func (r *AccountRepository) Reorder(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, reorderAccounts, userID, ids); err != nil {
		return fmt.Errorf("reorder accounts: %w", err)
	}

	return nil
}

const reconnectAccount = `
UPDATE accounts
SET status                   = 'active',
    last_error               = NULL,
    google_sub               = $3,
    google_hosted_domain     = $4,
    refresh_token_ciphertext = $5
WHERE user_id = $1
  AND id = $2;
`

func (r *AccountRepository) Reconnect(ctx context.Context, userID, id uuid.UUID, credentials domain.AccountCredentials) (domain.Account, error) {
	tag, err := r.pool.Exec(
		ctx,
		reconnectAccount,
		userID,
		id,
		credentials.GoogleSub,
		credentials.GoogleHostedDomain,
		credentials.RefreshTokenCiphertext,
	)
	if err != nil {
		return domain.Account{}, fmt.Errorf("reconnect account: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.Account{}, errs.ErrNotFound
	}

	return r.Find(ctx, userID, id)
}

const setDefaultAccount = `
UPDATE users AS u
SET default_account_id = $2
WHERE u.id = $1
  AND (
    $2::uuid IS NULL
    OR EXISTS (
        SELECT 1
        FROM accounts AS a
        WHERE a.user_id = $1
          AND a.id = $2
    )
  );
`

func (r *AccountRepository) SetDefault(ctx context.Context, userID uuid.UUID, id *uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, setDefaultAccount, userID, id)
	if err != nil {
		return fmt.Errorf("set default account: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const deleteAccount = `
DELETE FROM accounts
WHERE user_id = $1
  AND id = $2;
`

func (r *AccountRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteAccount, userID, id)
	if err != nil {
		return fmt.Errorf("delete account: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *AccountRepository) findOne(ctx context.Context, query string, args ...any) (domain.Account, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Account{}, fmt.Errorf("query account: %w", err)
	}

	account, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Account])
	if err != nil {
		return domain.Account{}, pgkit.NotFound(err)
	}

	return account, nil
}

const setAccountSyncResult = `
UPDATE accounts
SET status         = $3,
    last_error     = $4,
    last_synced_at = COALESCE($5, last_synced_at)
WHERE user_id = $1
  AND id = $2;
`

func (r *AccountRepository) SetSyncResult(ctx context.Context, userID, id uuid.UUID, result domain.AccountSyncResult) error {
	tag, err := r.pool.Exec(ctx, setAccountSyncResult, userID, id, result.Status, result.LastError, result.SyncedAt)
	if err != nil {
		return fmt.Errorf("set account sync result: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const listSyncableAccounts = selectAccount + `
WHERE a.status <> 'needs_reauth'
  AND u.terms_accepted_at >= $1
ORDER BY a.user_id, a.position, a.created_at, a.id;
`

func (r *AccountRepository) ListSyncable(ctx context.Context, termsAcceptedSince time.Time) ([]domain.Account, error) {
	rows, err := r.pool.Query(ctx, listSyncableAccounts, termsAcceptedSince)
	if err != nil {
		return nil, fmt.Errorf("query syncable accounts: %w", err)
	}

	accounts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Account])
	if err != nil {
		return nil, fmt.Errorf("collect syncable accounts: %w", err)
	}

	return accounts, nil
}
