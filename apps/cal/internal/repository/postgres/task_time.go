package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskTimeRepository struct {
	pool *pgxpool.Pool
}

func NewTaskTimeRepository(pool *pgxpool.Pool) *TaskTimeRepository {
	return &TaskTimeRepository{pool: pool}
}

const selectTaskTimes = `
SELECT
    t.task_external_id,
    t.start_minute
FROM task_times AS t
WHERE t.account_id = $1;
`

func (r *TaskTimeRepository) List(ctx context.Context, accountID uuid.UUID) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, selectTaskTimes, accountID)
	if err != nil {
		return nil, fmt.Errorf("query task times: %w", err)
	}

	times := map[string]int{}

	var (
		taskID string
		minute int
	)

	if _, err := pgx.ForEachRow(rows, []any{&taskID, &minute}, func() error {
		times[taskID] = minute

		return nil
	}); err != nil {
		return nil, fmt.Errorf("read task times: %w", err)
	}

	return times, nil
}

const upsertTaskTime = `
INSERT INTO task_times (
    account_id,
    task_external_id,
    start_minute
)
VALUES ($1, $2, $3)
ON CONFLICT (account_id, task_external_id) DO UPDATE
SET
    start_minute = EXCLUDED.start_minute,
    updated_at = now();
`

func (r *TaskTimeRepository) Set(ctx context.Context, accountID uuid.UUID, taskID string, startMinute int) error {
	if _, err := r.pool.Exec(ctx, upsertTaskTime, accountID, taskID, startMinute); err != nil {
		return fmt.Errorf("save task time: %w", err)
	}

	return nil
}

const deleteTaskTime = `
DELETE FROM task_times
WHERE account_id = $1
  AND task_external_id = $2;
`

func (r *TaskTimeRepository) Delete(ctx context.Context, accountID uuid.UUID, taskID string) error {
	if _, err := r.pool.Exec(ctx, deleteTaskTime, accountID, taskID); err != nil {
		return fmt.Errorf("delete task time: %w", err)
	}

	return nil
}
