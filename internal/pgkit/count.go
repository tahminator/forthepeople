package pgkit

import (
	"context"
	"fmt"
)

func Count(ctx context.Context, db DB, query string, args ...any) (int, error) {
	var total int

	err := db.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count: %w", err)
	}

	return total, nil
}
