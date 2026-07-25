package store

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/gograbtask/gograbtask/internal/domain"
)

func (s *Store) ReviewTask(
	ctx context.Context,
	id, actorID string,
	approve bool,
	comment string,
) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var oldStatus domain.TaskStatus
	err = tx.QueryRow(ctx, `SELECT status FROM tasks WHERE id=$1 FOR UPDATE`, id).Scan(&oldStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, err
	}
	if oldStatus != domain.StatusPendingReview {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	newStatus := domain.StatusRevisionNeeded
	eventType := "task_rejected"
	if approve {
		newStatus = domain.StatusScheduled
		eventType = "task_approved"
	}
	_, err = tx.Exec(ctx, `
		UPDATE tasks SET status=$2, audit_comment=$3, audit_by=$4,
			version=version+1, updated_at=now() WHERE id=$1`,
		id, newStatus, comment, actorID,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if err := addEvent(ctx, tx, id, actorID, eventType, oldStatus, newStatus, comment, nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) OpenTask(ctx context.Context, id, actorID string) (domain.Task, error) {
	return s.simpleTransition(ctx, id, actorID, []domain.TaskStatus{domain.StatusScheduled}, domain.StatusOpen, "claim_window_opened", "")
}

func (s *Store) CloseTask(ctx context.Context, id, actorID string) (domain.Task, error) {
	return s.simpleTransition(ctx, id, actorID, []domain.TaskStatus{domain.StatusOpen}, domain.StatusScheduled, "claim_window_closed", "")
}

func (s *Store) simpleTransition(
	ctx context.Context,
	id, actorID string,
	allowed []domain.TaskStatus,
	to domain.TaskStatus,
	eventType, comment string,
) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var from domain.TaskStatus
	err = tx.QueryRow(ctx, `SELECT status FROM tasks WHERE id=$1 FOR UPDATE`, id).Scan(&from)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, err
	}
	valid := false
	for _, status := range allowed {
		if from == status {
			valid = true
			break
		}
	}
	if !valid {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	_, err = tx.Exec(ctx, `
		UPDATE tasks SET status=$2, version=version+1, updated_at=now() WHERE id=$1`,
		id, to,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if err := addEvent(ctx, tx, id, actorID, eventType, from, to, comment, nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) BatchOpenWeek(ctx context.Context, weekKey, actorID string) ([]string, error) {
	return s.batchTransition(ctx, `
		SELECT id::text FROM tasks
		WHERE week_key=$1 AND status='scheduled'
		FOR UPDATE`,
		weekKey, actorID, domain.StatusScheduled, domain.StatusOpen, "claim_window_opened",
	)
}

func (s *Store) BatchCloseWeek(ctx context.Context, weekKey, actorID string) ([]string, error) {
	return s.batchTransition(ctx, `
		SELECT id::text FROM tasks
		WHERE week_key=$1 AND status='open'
		FOR UPDATE`,
		weekKey, actorID, domain.StatusOpen, domain.StatusScheduled, "claim_window_closed",
	)
}

func (s *Store) OpenDueTasks(ctx context.Context) ([]string, error) {
	return s.batchTransition(ctx, `
		SELECT id::text FROM tasks
		WHERE status='scheduled' AND scheduled_at IS NOT NULL AND scheduled_at <= now()
		FOR UPDATE SKIP LOCKED`,
		"", "", domain.StatusScheduled, domain.StatusOpen, "claim_window_opened",
	)
}

func (s *Store) batchTransition(
	ctx context.Context,
	query, selector, actorID string,
	from, to domain.TaskStatus,
	eventType string,
) ([]string, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var rows pgx.Rows
	if selector == "" {
		rows, err = tx.Query(ctx, query)
	} else {
		rows, err = tx.Query(ctx, query, selector)
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, err := tx.Exec(ctx, `
			UPDATE tasks SET status=$2, version=version+1, updated_at=now() WHERE id=$1`,
			id, to,
		); err != nil {
			return nil, err
		}
		if err := addEvent(ctx, tx, id, actorID, eventType, from, to, "", nil); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *Store) ClaimTask(ctx context.Context, id, userID string) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE tasks
		SET status='claimed', assignee_id=$2, version=version+1, updated_at=now()
		WHERE id=$1 AND status='open' AND assignee_id IS NULL
			AND (claim_deadline IS NULL OR claim_deadline > now())`,
		id, userID,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tasks WHERE id=$1)`, id).Scan(&exists)
		if !exists {
			return domain.Task{}, domain.ErrNotFound
		}
		return domain.Task{}, domain.ErrConflict
	}
	if err := addEvent(ctx, tx, id, userID, "task_claimed", domain.StatusOpen, domain.StatusClaimed, "", nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) ReturnTask(ctx context.Context, id, actorID string, elevated bool) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var from domain.TaskStatus
	var assigneeID string
	err = tx.QueryRow(ctx, `
		SELECT status, COALESCE(assignee_id::text, '') FROM tasks WHERE id=$1 FOR UPDATE`,
		id,
	).Scan(&from, &assigneeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, err
	}
	if from != domain.StatusClaimed && from != domain.StatusSubmissionFix {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	if !elevated && assigneeID != actorID {
		return domain.Task{}, domain.ErrForbidden
	}
	_, err = tx.Exec(ctx, `
		UPDATE tasks SET status='open', assignee_id=NULL, feedback='',
			material_path='', material_name='', audit_comment='',
			version=version+1, updated_at=now() WHERE id=$1`,
		id,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if err := addEvent(ctx, tx, id, actorID, "task_returned", from, domain.StatusOpen, "", nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) TransferTask(ctx context.Context, id, actorID, targetID string, elevated bool) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var status domain.TaskStatus
	var assigneeID string
	err = tx.QueryRow(ctx, `
		SELECT status, COALESCE(assignee_id::text, '') FROM tasks WHERE id=$1 FOR UPDATE`,
		id,
	).Scan(&status, &assigneeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, err
	}
	if status != domain.StatusClaimed && status != domain.StatusSubmissionFix {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	if !elevated && assigneeID != actorID {
		return domain.Task{}, domain.ErrForbidden
	}
	tag, err := tx.Exec(ctx, `
		UPDATE tasks SET assignee_id=$2, version=version+1, updated_at=now()
		WHERE id=$1 AND EXISTS(SELECT 1 FROM users WHERE id=$2 AND active=true)`,
		id, targetID,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if tag.RowsAffected() == 0 {
		return domain.Task{}, domain.ErrInvalidInput
	}
	if err := addEvent(ctx, tx, id, actorID, "task_transferred", status, status, "", map[string]any{"assignee_id": targetID}); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) SubmitTask(
	ctx context.Context,
	id, actorID, feedback, materialPath, materialName string,
) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var from domain.TaskStatus
	var assigneeID string
	var existingPath, existingName string
	err = tx.QueryRow(ctx, `
		SELECT status, COALESCE(assignee_id::text, ''), material_path, material_name
		FROM tasks WHERE id=$1 FOR UPDATE`,
		id,
	).Scan(&from, &assigneeID, &existingPath, &existingName)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, err
	}
	if from != domain.StatusClaimed && from != domain.StatusSubmissionFix {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	if assigneeID != actorID {
		return domain.Task{}, domain.ErrForbidden
	}
	if materialPath == "" {
		materialPath, materialName = existingPath, existingName
	}
	_, err = tx.Exec(ctx, `
		UPDATE tasks SET status='waiting_review', feedback=$2, material_path=$3,
			material_name=$4, version=version+1, updated_at=now()
		WHERE id=$1`,
		id, feedback, materialPath, materialName,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if err := addEvent(ctx, tx, id, actorID, "submission_created", from, domain.StatusWaitingReview, "", nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) ReviewSubmission(
	ctx context.Context,
	id, actorID, action, comment string,
) (domain.Task, error) {
	to := domain.StatusSubmissionFix
	eventType := "submission_changes_requested"
	switch action {
	case "approve":
		to, eventType = domain.StatusCompleted, "submission_approved"
	case "request_changes":
	case "void":
		to, eventType = domain.StatusVoided, "task_voided"
	default:
		return domain.Task{}, domain.ErrInvalidInput
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		UPDATE tasks SET status=$2, audit_comment=$3, audit_by=$4,
			version=version+1, updated_at=now()
		WHERE id=$1 AND status='waiting_review'`,
		id, to, comment, actorID,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tasks WHERE id=$1)`, id).Scan(&exists)
		if !exists {
			return domain.Task{}, domain.ErrNotFound
		}
		return domain.Task{}, domain.ErrInvalidTransition
	}
	if err := addEvent(ctx, tx, id, actorID, eventType, domain.StatusWaitingReview, to, comment, nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

type preferenceCandidate struct {
	TaskID   string
	UserID   string
	Rank     int
	Username string
}

func (s *Store) AssignPreferences(ctx context.Context, weekKey, actorID string) ([]string, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
		SELECT p.task_id::text, p.user_id::text, p.rank, u.username
		FROM task_preferences p
		JOIN tasks t ON t.id=p.task_id
		JOIN users u ON u.id=p.user_id
		WHERE p.week_key=$1 AND t.status IN ('scheduled','open')
			AND t.assignee_id IS NULL AND u.active=true
		ORDER BY t.code, p.rank, p.created_at
		FOR UPDATE OF t`,
		weekKey,
	)
	if err != nil {
		return nil, err
	}
	grouped := map[string][]preferenceCandidate{}
	var taskIDs []string
	for rows.Next() {
		var candidate preferenceCandidate
		if err := rows.Scan(&candidate.TaskID, &candidate.UserID, &candidate.Rank, &candidate.Username); err != nil {
			rows.Close()
			return nil, err
		}
		if _, ok := grouped[candidate.TaskID]; !ok {
			taskIDs = append(taskIDs, candidate.TaskID)
		}
		grouped[candidate.TaskID] = append(grouped[candidate.TaskID], candidate)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(taskIDs)
	assignedPerUser := map[string]int{}
	var assignedTaskIDs []string
	for _, taskID := range taskIDs {
		candidates := grouped[taskID]
		sort.SliceStable(candidates, func(i, j int) bool {
			if assignedPerUser[candidates[i].UserID] != assignedPerUser[candidates[j].UserID] {
				return assignedPerUser[candidates[i].UserID] < assignedPerUser[candidates[j].UserID]
			}
			if candidates[i].Rank != candidates[j].Rank {
				return candidates[i].Rank < candidates[j].Rank
			}
			return candidates[i].Username < candidates[j].Username
		})
		var winner *preferenceCandidate
		for i := range candidates {
			if assignedPerUser[candidates[i].UserID] == 0 {
				winner = &candidates[i]
				break
			}
		}
		if winner == nil {
			continue
		}
		tag, err := tx.Exec(ctx, `
			UPDATE tasks SET status='claimed', assignee_id=$2,
				version=version+1, updated_at=now()
			WHERE id=$1 AND status IN ('scheduled','open') AND assignee_id IS NULL`,
			taskID, winner.UserID,
		)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		assignedPerUser[winner.UserID]++
		assignedTaskIDs = append(assignedTaskIDs, taskID)
		if err := addEvent(ctx, tx, taskID, actorID, "preference_assigned", "", domain.StatusClaimed, "", map[string]any{
			"assignee_id": winner.UserID,
			"rank":        winner.Rank,
		}); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return assignedTaskIDs, nil
}

func (s *Store) ExpiredOpenTasks(ctx context.Context) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id::text FROM tasks
		WHERE status='open' AND claim_deadline IS NOT NULL AND claim_deadline <= $1`,
		time.Now(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
