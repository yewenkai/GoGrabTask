package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/gograbtask/gograbtask/internal/auth"
	"github.com/gograbtask/gograbtask/internal/config"
	"github.com/gograbtask/gograbtask/internal/domain"
	"github.com/gograbtask/gograbtask/internal/realtime"
	"github.com/gograbtask/gograbtask/internal/store"
)

var weekPattern = regexp.MustCompile(`^\d{4}W(0[1-9]|[1-4]\d|5[0-3])$`)

type Service struct {
	Store    *store.Store
	Sessions *auth.Manager
	Redis    *redis.Client
	Broker   *realtime.Broker
	Config   config.Config
}

type CreateUserInput struct {
	Username    string      `json:"username"`
	Password    string      `json:"password"`
	DisplayName string      `json:"display_name"`
	Email       string      `json:"email"`
	Department  string      `json:"department"`
	Role        domain.Role `json:"role"`
}

type UpdateUserInput struct {
	DisplayName string      `json:"display_name"`
	Email       string      `json:"email"`
	Department  string      `json:"department"`
	Role        domain.Role `json:"role"`
	Active      bool        `json:"active"`
}

type CreateTaskInput struct {
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Points        int        `json:"points"`
	Department    string     `json:"department"`
	ScheduledAt   *time.Time `json:"scheduled_at"`
	ClaimDeadline *time.Time `json:"claim_deadline"`
	WeekKey       string     `json:"week_key"`
}

type UpdateTaskInput struct {
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Points          int        `json:"points"`
	ScheduledAt     *time.Time `json:"scheduled_at"`
	ClaimDeadline   *time.Time `json:"claim_deadline"`
	WeekKey         string     `json:"week_key"`
	SubmitForReview bool       `json:"submit_for_review"`
}

func (s *Service) Bootstrap(ctx context.Context) error {
	count, err := s.Store.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count == 0 {
		hash, err := auth.HashPassword(s.Config.BootstrapAdminPassword)
		if err != nil {
			return fmt.Errorf("bootstrap admin password: %w", err)
		}
		if _, err := s.Store.CreateUser(
			ctx,
			s.Config.BootstrapAdminUsername,
			hash,
			s.Config.BootstrapAdminName,
			"",
			s.Config.BootstrapDepartment,
			domain.RoleSuper,
			false,
		); err != nil {
			return fmt.Errorf("create bootstrap administrator: %w", err)
		}
	}
	if s.Config.SeedDemoData {
		return s.seedDemoData(ctx)
	}
	return nil
}

func (s *Service) seedDemoData(ctx context.Context) error {
	admin, err := s.Store.GetUserByUsername(ctx, s.Config.BootstrapAdminUsername)
	if err != nil {
		return err
	}
	demoUsers := []struct {
		username, password, name, department string
		role                                 domain.Role
	}{
		{"reviewer", "reviewer123", "Jordan Lee", "Platform", domain.RoleReviewer},
		{"alex", "alex12345", "Alex Morgan", "Platform", domain.RoleMember},
		{"jamie", "jamie12345", "Jamie Davis", "Growth", domain.RoleMember},
	}
	for _, item := range demoUsers {
		if _, err := s.Store.GetUserByUsername(ctx, item.username); err == nil {
			continue
		}
		hash, _ := auth.HashPassword(item.password)
		if _, err := s.Store.CreateUser(ctx, item.username, hash, item.name, "", item.department, item.role, false); err != nil {
			return err
		}
	}
	page, err := s.Store.ListTasks(ctx, domain.TaskFilter{Page: 1, PageSize: 1})
	if err != nil || page.Total > 0 {
		return err
	}
	year, week := time.Now().ISOWeek()
	weekKey := fmt.Sprintf("%04dW%02d", year, week)
	start := time.Now().Add(-time.Hour)
	deadline := time.Now().Add(7 * 24 * time.Hour)
	demos := []struct {
		title, description, department string
		points                         int
		status                         domain.TaskStatus
	}{
		{"Support knowledge base cleanup", "Archive outdated articles, repair broken links, and tag owners for the remaining support content.", "Platform", 3, domain.StatusOpen},
		{"Q3 outreach plan", "Define targets, messaging, and campaign calendar.", "Growth", 5, domain.StatusOpen},
		{"Security training refresh", "Review the current content and update the hands-on labs.", "Platform", 3, domain.StatusScheduled},
		{"CI pipeline optimization", "Reduce build times and improve caching.", "Platform", 8, domain.StatusOpen},
	}
	for _, item := range demos {
		if _, err := s.Store.CreateTask(
			ctx, item.title, item.description, item.points, item.department, item.status,
			&start, &deadline, weekKey, admin.ID,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Login(ctx context.Context, username, password string) (domain.User, string, time.Time, error) {
	record, err := s.Store.GetUserByUsername(ctx, username)
	if err != nil || !record.Active || !auth.CheckPassword(record.PasswordHash, password) {
		return domain.User{}, "", time.Time{}, domain.ErrUnauthorized
	}
	token, expiresAt, err := s.Sessions.Issue(ctx, record.User)
	return record.User, token, expiresAt, err
}

func (s *Service) CreateUser(ctx context.Context, actor domain.User, input CreateUserInput) (domain.User, error) {
	if actor.Role != domain.RoleSuper && actor.Role != domain.RoleAdmin {
		return domain.User{}, domain.ErrForbidden
	}
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Department = strings.TrimSpace(input.Department)
	if input.Username == "" || input.DisplayName == "" || input.Department == "" || !domain.ValidRoles[input.Role] {
		return domain.User{}, domain.ErrInvalidInput
	}
	if actor.Role != domain.RoleSuper && (input.Department != actor.Department || !actor.Role.CanManage(input.Role)) {
		return domain.User{}, domain.ErrForbidden
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
	return s.Store.CreateUser(
		ctx, input.Username, hash, input.DisplayName, input.Email,
		input.Department, input.Role, true,
	)
}

func (s *Service) UpdateUser(ctx context.Context, actor domain.User, id string, input UpdateUserInput) (domain.User, error) {
	target, err := s.Store.GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	if actor.Role != domain.RoleSuper &&
		(actor.Role != domain.RoleAdmin || target.Department != actor.Department || !actor.Role.CanManage(target.Role)) {
		return domain.User{}, domain.ErrForbidden
	}
	if target.Role == domain.RoleSuper && actor.ID != target.ID {
		return domain.User{}, domain.ErrForbidden
	}
	if !domain.ValidRoles[input.Role] || strings.TrimSpace(input.DisplayName) == "" || strings.TrimSpace(input.Department) == "" {
		return domain.User{}, domain.ErrInvalidInput
	}
	if actor.Role != domain.RoleSuper && (input.Department != actor.Department || !actor.Role.CanManage(input.Role)) {
		return domain.User{}, domain.ErrForbidden
	}
	user, err := s.Store.UpdateUser(
		ctx, id, input.DisplayName, input.Email, input.Department, input.Role, input.Active,
	)
	if err == nil && !input.Active {
		_ = s.Sessions.RevokeUser(ctx, id)
	}
	return user, err
}

func (s *Service) ResetPassword(ctx context.Context, actor domain.User, id string) (string, error) {
	target, err := s.Store.GetUserByID(ctx, id)
	if err != nil {
		return "", err
	}
	if actor.Role != domain.RoleSuper &&
		(actor.Role != domain.RoleAdmin || target.Department != actor.Department || !actor.Role.CanManage(target.Role)) {
		return "", domain.ErrForbidden
	}
	password, err := randomPassword(14)
	if err != nil {
		return "", err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", err
	}
	if err := s.Store.SetPassword(ctx, id, hash, true); err != nil {
		return "", err
	}
	_ = s.Sessions.RevokeUser(ctx, id)
	return password, nil
}

func (s *Service) ChangePassword(ctx context.Context, user domain.User, oldPassword, newPassword string) error {
	record, err := s.Store.GetUserByUsername(ctx, user.Username)
	if err != nil || !auth.CheckPassword(record.PasswordHash, oldPassword) {
		return domain.ErrUnauthorized
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
	if err := s.Store.SetPassword(ctx, user.ID, hash, false); err != nil {
		return err
	}
	return nil
}

func (s *Service) CreateTask(ctx context.Context, actor domain.User, input CreateTaskInput) (domain.Task, error) {
	if !actor.Role.CanCreateTask() {
		return domain.Task{}, domain.ErrForbidden
	}
	if err := validateTaskInput(input.Title, input.Description, input.Points, input.WeekKey, input.ScheduledAt, input.ClaimDeadline); err != nil {
		return domain.Task{}, err
	}
	department := actor.Department
	if actor.Role == domain.RoleSuper && strings.TrimSpace(input.Department) != "" {
		department = strings.TrimSpace(input.Department)
	}
	status := domain.StatusPendingReview
	if actor.Role == domain.RoleSuper {
		status = domain.StatusScheduled
	}
	task, err := s.Store.CreateTask(
		ctx, input.Title, input.Description, input.Points, department, status,
		input.ScheduledAt, input.ClaimDeadline, input.WeekKey, actor.ID,
	)
	s.publishTask(ctx, "task.created", task, err)
	return task, err
}

func (s *Service) UpdateTask(ctx context.Context, actor domain.User, id string, input UpdateTaskInput) (domain.Task, error) {
	task, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	canEdit := actor.Role == domain.RoleSuper ||
		(actor.Role == domain.RoleAdmin && actor.Department == task.Department) ||
		(actor.ID == task.CreatedByID && (task.Status == domain.StatusPendingReview || task.Status == domain.StatusRevisionNeeded))
	if !canEdit {
		return domain.Task{}, domain.ErrForbidden
	}
	if err := validateTaskInput(input.Title, input.Description, input.Points, input.WeekKey, input.ScheduledAt, input.ClaimDeadline); err != nil {
		return domain.Task{}, err
	}
	updated, err := s.Store.UpdateTaskDetails(
		ctx, id, input.Title, input.Description, input.Points, input.ScheduledAt,
		input.ClaimDeadline, input.WeekKey, actor.ID, input.SubmitForReview,
	)
	s.publishTask(ctx, "task.updated", updated, err)
	return updated, err
}

func (s *Service) DeleteTask(ctx context.Context, actor domain.User, id string) error {
	task, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return err
	}
	if actor.Role != domain.RoleSuper && (actor.Role != domain.RoleAdmin || task.Department != actor.Department) {
		return domain.ErrForbidden
	}
	if err := s.Store.DeleteTask(ctx, id); err != nil {
		return err
	}
	s.Broker.Publish(ctx, realtime.Event{Type: "task.deleted", TaskID: id})
	return nil
}

func (s *Service) ReviewTask(ctx context.Context, actor domain.User, id string, approve bool, comment string) (domain.Task, error) {
	task, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	if actor.Role != domain.RoleSuper &&
		((actor.Role != domain.RoleReviewer && actor.Role != domain.RoleAdmin) || actor.Department != task.Department) {
		return domain.Task{}, domain.ErrForbidden
	}
	if !approve && strings.TrimSpace(comment) == "" {
		return domain.Task{}, domain.ErrInvalidInput
	}
	updated, err := s.Store.ReviewTask(ctx, id, actor.ID, approve, comment)
	s.publishTask(ctx, "task.reviewed", updated, err)
	return updated, err
}

func (s *Service) SetTaskOpen(ctx context.Context, actor domain.User, id string, open bool) (domain.Task, error) {
	task, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	if actor.Role != domain.RoleSuper && (actor.Role != domain.RoleAdmin || actor.Department != task.Department) {
		return domain.Task{}, domain.ErrForbidden
	}
	var updated domain.Task
	if open {
		updated, err = s.Store.OpenTask(ctx, id, actor.ID)
	} else {
		updated, err = s.Store.CloseTask(ctx, id, actor.ID)
	}
	s.publishTask(ctx, "task.window_changed", updated, err)
	return updated, err
}

func (s *Service) BatchWindow(ctx context.Context, actor domain.User, weekKey string, open bool) (int, error) {
	if actor.Role != domain.RoleSuper || !weekPattern.MatchString(weekKey) {
		return 0, domain.ErrForbidden
	}
	var ids []string
	var err error
	if open {
		ids, err = s.Store.BatchOpenWeek(ctx, weekKey, actor.ID)
	} else {
		ids, err = s.Store.BatchCloseWeek(ctx, weekKey, actor.ID)
	}
	if err == nil {
		s.Broker.Publish(ctx, realtime.Event{Type: "task.batch_changed", Message: weekKey, Count: len(ids)})
	}
	return len(ids), err
}

func (s *Service) ClaimTask(ctx context.Context, actor domain.User, id string) (domain.Task, error) {
	if !actor.Role.CanClaimTask() {
		return domain.Task{}, domain.ErrForbidden
	}
	task, err := s.Store.ClaimTask(ctx, id, actor.ID)
	s.publishTask(ctx, "task.claimed", task, err)
	return task, err
}

func (s *Service) ReturnTask(ctx context.Context, actor domain.User, id string) (domain.Task, error) {
	elevated := actor.Role == domain.RoleSuper || actor.Role == domain.RoleAdmin
	task, err := s.Store.ReturnTask(ctx, id, actor.ID, elevated)
	s.publishTask(ctx, "task.returned", task, err)
	return task, err
}

func (s *Service) TransferTask(ctx context.Context, actor domain.User, id, targetID string) (domain.Task, error) {
	target, err := s.Store.GetUserByID(ctx, targetID)
	if err != nil || !target.Active {
		return domain.Task{}, domain.ErrInvalidInput
	}
	task, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	elevated := actor.Role == domain.RoleSuper || actor.Role == domain.RoleAdmin
	if !elevated && target.Department != actor.Department {
		return domain.Task{}, domain.ErrForbidden
	}
	if actor.Role == domain.RoleAdmin && task.Department != actor.Department {
		return domain.Task{}, domain.ErrForbidden
	}
	updated, err := s.Store.TransferTask(ctx, id, actor.ID, targetID, elevated)
	s.publishTask(ctx, "task.transferred", updated, err)
	return updated, err
}

func (s *Service) SubmitTask(
	ctx context.Context,
	actor domain.User,
	id, feedback, materialPath, materialName string,
) (domain.Task, error) {
	if strings.TrimSpace(feedback) == "" && materialPath == "" {
		return domain.Task{}, domain.ErrInvalidInput
	}
	task, err := s.Store.SubmitTask(ctx, id, actor.ID, feedback, materialPath, materialName)
	s.publishTask(ctx, "task.submitted", task, err)
	return task, err
}

func (s *Service) ReviewSubmission(
	ctx context.Context,
	actor domain.User,
	id, action, comment string,
) (domain.Task, error) {
	task, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}
	if actor.Role != domain.RoleSuper && (actor.Role != domain.RoleAdmin || actor.Department != task.Department) {
		return domain.Task{}, domain.ErrForbidden
	}
	if action != "approve" && strings.TrimSpace(comment) == "" {
		return domain.Task{}, domain.ErrInvalidInput
	}
	updated, err := s.Store.ReviewSubmission(ctx, id, actor.ID, action, comment)
	s.publishTask(ctx, "task.submission_reviewed", updated, err)
	return updated, err
}

func (s *Service) SetPreferences(ctx context.Context, actor domain.User, weekKey string, taskIDs []string) error {
	if !weekPattern.MatchString(weekKey) || len(taskIDs) > s.Config.MaxPreferences {
		return domain.ErrInvalidInput
	}
	seen := map[string]bool{}
	for _, id := range taskIDs {
		if _, err := uuid.Parse(id); err != nil || seen[id] {
			return domain.ErrInvalidInput
		}
		seen[id] = true
	}
	return s.Store.SetPreferences(ctx, actor.ID, weekKey, taskIDs)
}

func (s *Service) AssignPreferences(ctx context.Context, actor domain.User, weekKey string) (int, error) {
	if (actor.Role != domain.RoleSuper && actor.Role != domain.RoleAdmin) || !weekPattern.MatchString(weekKey) {
		return 0, domain.ErrForbidden
	}
	ids, err := s.Store.AssignPreferences(ctx, weekKey, actor.ID)
	if err == nil {
		s.Broker.Publish(ctx, realtime.Event{Type: "preferences.assigned", Message: weekKey, Count: len(ids)})
	}
	return len(ids), err
}

func (s *Service) PublicSettings(ctx context.Context) (domain.PublicSettings, error) {
	enabled, hash, err := s.Store.GetPublicAccess(ctx)
	return domain.PublicSettings{
		Enabled: enabled, PasswordRequired: hash != "", MaxPreferences: s.Config.MaxPreferences,
	}, err
}

func (s *Service) SetPublicSettings(
	ctx context.Context,
	actor domain.User,
	enabled bool,
	password string,
	clearPassword bool,
) (domain.PublicSettings, error) {
	if actor.Role != domain.RoleSuper {
		return domain.PublicSettings{}, domain.ErrForbidden
	}
	_, currentHash, err := s.Store.GetPublicAccess(ctx)
	if err != nil {
		return domain.PublicSettings{}, err
	}
	hash := currentHash
	if clearPassword {
		hash = ""
	} else if password != "" {
		hash, err = auth.HashPassword(password)
		if err != nil {
			return domain.PublicSettings{}, domain.ErrInvalidInput
		}
	}
	if err := s.Store.SetPublicAccess(ctx, enabled, hash, actor.ID); err != nil {
		return domain.PublicSettings{}, err
	}
	return s.PublicSettings(ctx)
}

func (s *Service) AuthorizePublic(ctx context.Context, password string) error {
	enabled, hash, err := s.Store.GetPublicAccess(ctx)
	if err != nil {
		return err
	}
	if enabled {
		return nil
	}
	if hash == "" || !auth.CheckPassword(hash, password) {
		return domain.ErrUnauthorized
	}
	return nil
}

func (s *Service) RunScheduler(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ids, err := s.Store.OpenDueTasks(ctx)
			if err == nil && len(ids) > 0 {
				s.Broker.Publish(ctx, realtime.Event{Type: "task.auto_opened", Count: len(ids)})
			}
		}
	}
}

func (s *Service) publishTask(ctx context.Context, eventType string, task domain.Task, err error) {
	if err == nil {
		s.Broker.Publish(ctx, realtime.Event{Type: eventType, TaskID: task.ID})
	}
}

func validateTaskInput(
	title, description string,
	points int,
	weekKey string,
	scheduledAt, deadline *time.Time,
) error {
	if strings.TrimSpace(title) == "" || len(strings.TrimSpace(title)) > 200 ||
		len(description) > 10000 || points < 0 || points > 100000 ||
		!weekPattern.MatchString(weekKey) {
		return domain.ErrInvalidInput
	}
	if scheduledAt != nil && deadline != nil && !deadline.After(*scheduledAt) {
		return domain.ErrInvalidInput
	}
	return nil
}

func randomPassword(length int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	if length < 8 {
		length = 8
	}
	output := make([]byte, length)
	for i := range output {
		value, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		output[i] = alphabet[value.Int64()]
	}
	output[0] = 'A'
	output[1] = '7'
	return string(output), nil
}

func IsDomainError(err error, target error) bool {
	return errors.Is(err, target)
}
