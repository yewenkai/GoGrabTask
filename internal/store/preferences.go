package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/gograbtask/gograbtask/internal/domain"
)

func (s *Store) SetPreferences(
	ctx context.Context,
	userID, weekKey string,
	taskIDs []string,
) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		DELETE FROM task_preferences WHERE user_id=$1 AND week_key=$2`,
		userID, weekKey,
	); err != nil {
		return err
	}
	for index, taskID := range taskIDs {
		tag, err := tx.Exec(ctx, `
			INSERT INTO task_preferences(user_id, task_id, week_key, rank)
			SELECT $1::uuid, t.id, $2::varchar, $4::integer
			FROM tasks t
			WHERE t.id=$3::uuid AND t.week_key=$2::varchar AND t.status IN ('scheduled','open')
				AND t.assignee_id IS NULL`,
			userID, weekKey, taskID, index+1,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrInvalidInput
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) ListPreferences(ctx context.Context, userID, weekKey string) ([]domain.Preference, error) {
	query := `
		SELECT p.id::text, p.user_id::text, u.username, u.display_name,
			p.task_id::text, t.code, t.title, p.week_key, p.rank, p.created_at
		FROM task_preferences p
		JOIN users u ON u.id=p.user_id
		JOIN tasks t ON t.id=p.task_id
		WHERE p.week_key=$1`
	args := []any{weekKey}
	if userID != "" {
		query += ` AND p.user_id=$2`
		args = append(args, userID)
	}
	query += ` ORDER BY u.username, p.rank`
	rows, err := s.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	preferences := make([]domain.Preference, 0)
	for rows.Next() {
		var preference domain.Preference
		if err := rows.Scan(
			&preference.ID, &preference.UserID, &preference.Username,
			&preference.DisplayName, &preference.TaskID, &preference.TaskCode,
			&preference.TaskTitle, &preference.WeekKey, &preference.Rank,
			&preference.CreatedAt,
		); err != nil {
			return nil, err
		}
		preferences = append(preferences, preference)
	}
	return preferences, rows.Err()
}

func (s *Store) ListWeeks(ctx context.Context) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `SELECT DISTINCT week_key FROM tasks ORDER BY week_key DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	weeks := make([]string, 0)
	for rows.Next() {
		var week string
		if err := rows.Scan(&week); err != nil {
			return nil, err
		}
		weeks = append(weeks, week)
	}
	return weeks, rows.Err()
}

func (s *Store) CountPreferences(ctx context.Context, userID, weekKey string) (int, error) {
	var count int
	err := s.Pool.QueryRow(ctx, `
		SELECT count(*) FROM task_preferences WHERE user_id=$1 AND week_key=$2`,
		userID, weekKey,
	).Scan(&count)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return count, err
}
