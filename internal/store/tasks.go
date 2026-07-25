package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/gograbtask/gograbtask/internal/domain"
)

const taskSelect = `
	SELECT
		t.id::text, t.code, t.title, t.description, t.points, t.department, t.status,
		COALESCE(t.assignee_id::text, ''), COALESCE(assignee.username, ''),
		COALESCE(assignee.display_name, ''), t.feedback, t.material_path, t.material_name,
		t.audit_comment, COALESCE(t.audit_by::text, ''), t.scheduled_at, t.claim_deadline,
		t.week_key, t.created_by::text, creator.display_name, t.created_at, t.updated_at,
		t.version, (SELECT count(*) FROM task_preferences p WHERE p.task_id=t.id)
	FROM tasks t
	LEFT JOIN users assignee ON assignee.id=t.assignee_id
	JOIN users creator ON creator.id=t.created_by`

func scanTask(row pgx.Row) (domain.Task, error) {
	var task domain.Task
	err := row.Scan(
		&task.ID, &task.Code, &task.Title, &task.Description, &task.Points, &task.Department,
		&task.Status, &task.AssigneeID, &task.AssigneeUsername, &task.AssigneeName,
		&task.Feedback, &task.MaterialPath, &task.MaterialName, &task.AuditComment,
		&task.AuditBy, &task.ScheduledAt, &task.ClaimDeadline, &task.WeekKey,
		&task.CreatedByID, &task.CreatedByName, &task.CreatedAt, &task.UpdatedAt,
		&task.Version, &task.PreferenceCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	task.HasMaterial = task.MaterialPath != ""
	return task, err
}

func (s *Store) GetTask(ctx context.Context, id string) (domain.Task, error) {
	return scanTask(s.Pool.QueryRow(ctx, taskSelect+` WHERE t.id=$1`, id))
}

func (s *Store) GetTaskByCode(ctx context.Context, code string) (domain.Task, error) {
	return scanTask(s.Pool.QueryRow(ctx, taskSelect+` WHERE t.code=$1`, code))
}

func taskWhere(filter domain.TaskFilter) (string, []any) {
	conditions := []string{"1=1"}
	args := make([]any, 0, 6)
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if filter.WeekKey != "" {
		add("t.week_key=$%d", filter.WeekKey)
	}
	if filter.Status != "" {
		add("t.status=$%d", filter.Status)
	}
	if filter.Department != "" {
		add("t.department=$%d", filter.Department)
	}
	if filter.AssigneeID != "" {
		add("t.assignee_id=$%d", filter.AssigneeID)
	}
	if filter.CreatedByID != "" {
		add("t.created_by=$%d", filter.CreatedByID)
	}
	if filter.Search != "" {
		args = append(args, filter.Search)
		position := len(args)
		conditions = append(conditions, fmt.Sprintf(
			"(t.title ILIKE '%%' || $%d || '%%' OR t.description ILIKE '%%' || $%d || '%%' OR t.code ILIKE '%%' || $%d || '%%')",
			position, position, position,
		))
	}
	return strings.Join(conditions, " AND "), args
}

func (s *Store) ListTasks(ctx context.Context, filter domain.TaskFilter) (domain.TaskPage, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	where, args := taskWhere(filter)
	var total int64
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM tasks t WHERE `+where, args...).Scan(&total); err != nil {
		return domain.TaskPage{}, err
	}
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := s.Pool.Query(ctx,
		taskSelect+` WHERE `+where+fmt.Sprintf(` ORDER BY t.created_at DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)),
		args...,
	)
	if err != nil {
		return domain.TaskPage{}, err
	}
	defer rows.Close()
	tasks := make([]domain.Task, 0, filter.PageSize)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return domain.TaskPage{}, err
		}
		tasks = append(tasks, task)
	}
	return domain.TaskPage{
		Items: tasks, Total: total, Page: filter.Page, PageSize: filter.PageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(filter.PageSize))),
	}, rows.Err()
}

func (s *Store) DashboardStats(ctx context.Context) (domain.DashboardStats, error) {
	var stats domain.DashboardStats
	err := s.Pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE status='open'),
			count(*) FILTER (WHERE status='claimed'),
			count(*) FILTER (WHERE status='waiting_review'),
			count(*) FILTER (
				WHERE status='completed'
				AND updated_at >= date_trunc('week', now())
			)
		FROM tasks`,
	).Scan(&stats.Open, &stats.Claimed, &stats.WaitingReview, &stats.CompletedWeek)
	return stats, err
}

func (s *Store) CreateTask(
	ctx context.Context,
	title, description string,
	points int,
	department string,
	status domain.TaskStatus,
	scheduledAt, claimDeadline *time.Time,
	weekKey, actorID string,
) (domain.Task, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var sequence int64
	err = tx.QueryRow(ctx, `
		INSERT INTO task_sequences(week_key, next_value) VALUES($1, 1)
		ON CONFLICT(week_key) DO UPDATE SET next_value=task_sequences.next_value+1
		RETURNING next_value`,
		weekKey,
	).Scan(&sequence)
	if err != nil {
		return domain.Task{}, err
	}
	code := fmt.Sprintf("%sT%03d", weekKey, sequence)
	var taskID string
	err = tx.QueryRow(ctx, `
		INSERT INTO tasks (
			code, title, description, points, department, status,
			scheduled_at, claim_deadline, week_key, created_by
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id::text`,
		code, strings.TrimSpace(title), strings.TrimSpace(description), points,
		strings.TrimSpace(department), status, scheduledAt, claimDeadline, weekKey, actorID,
	).Scan(&taskID)
	if err != nil {
		return domain.Task{}, err
	}
	if err := addEvent(ctx, tx, taskID, actorID, "task_created", "", status, "", nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, taskID)
}

func (s *Store) UpdateTaskDetails(
	ctx context.Context,
	id, title, description string,
	points int,
	scheduledAt, claimDeadline *time.Time,
	weekKey, actorID string,
	submitForReview bool,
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
	if oldStatus != domain.StatusPendingReview && oldStatus != domain.StatusRevisionNeeded && oldStatus != domain.StatusScheduled {
		return domain.Task{}, domain.ErrInvalidTransition
	}
	newStatus := oldStatus
	eventType := "task_updated"
	if submitForReview && oldStatus == domain.StatusRevisionNeeded {
		newStatus = domain.StatusPendingReview
		eventType = "task_resubmitted"
	}
	_, err = tx.Exec(ctx, `
		UPDATE tasks SET title=$2, description=$3, points=$4, scheduled_at=$5,
			claim_deadline=$6, week_key=$7, status=$8, version=version+1, updated_at=now()
		WHERE id=$1`,
		id, strings.TrimSpace(title), strings.TrimSpace(description), points,
		scheduledAt, claimDeadline, weekKey, newStatus,
	)
	if err != nil {
		return domain.Task{}, err
	}
	if err := addEvent(ctx, tx, id, actorID, eventType, oldStatus, newStatus, "", nil); err != nil {
		return domain.Task{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) DeleteTask(ctx context.Context, id string) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func addEvent(
	ctx context.Context,
	tx pgx.Tx,
	taskID, actorID, eventType string,
	fromStatus, toStatus domain.TaskStatus,
	comment string,
	metadata map[string]any,
) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	body, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	var actor any
	if actorID != "" {
		actor = actorID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO task_events (
			task_id, actor_id, event_type, from_status, to_status, comment, metadata
		) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		taskID, actor, eventType, fromStatus, toStatus, strings.TrimSpace(comment), body,
	)
	return err
}

func (s *Store) ListTaskEvents(ctx context.Context, taskID string) ([]domain.TaskEvent, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT e.id::text, e.task_id::text, COALESCE(e.actor_id::text, ''),
			COALESCE(u.display_name, ''), e.event_type, e.from_status, e.to_status,
			e.comment, e.metadata, e.created_at
		FROM task_events e
		LEFT JOIN users u ON u.id=e.actor_id
		WHERE e.task_id=$1
		ORDER BY e.created_at DESC`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]domain.TaskEvent, 0)
	for rows.Next() {
		var event domain.TaskEvent
		var metadata []byte
		if err := rows.Scan(
			&event.ID, &event.TaskID, &event.ActorID, &event.ActorName, &event.EventType,
			&event.FromStatus, &event.ToStatus, &event.Comment, &metadata, &event.CreatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metadata, &event.Metadata)
		events = append(events, event)
	}
	return events, rows.Err()
}
