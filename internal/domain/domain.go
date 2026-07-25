package domain

import (
	"errors"
	"time"
)

type Role string

const (
	RoleSuper    Role = "super"
	RoleAdmin    Role = "admin"
	RoleReviewer Role = "reviewer"
	RoleMember   Role = "member"
)

var ValidRoles = map[Role]bool{
	RoleSuper: true, RoleAdmin: true, RoleReviewer: true, RoleMember: true,
}

func (r Role) CanManage(target Role) bool {
	order := map[Role]int{RoleMember: 1, RoleReviewer: 2, RoleAdmin: 3, RoleSuper: 4}
	return order[r] > order[target]
}

func (r Role) CanCreateTask() bool {
	return r == RoleSuper || r == RoleAdmin || r == RoleReviewer
}

func (r Role) CanClaimTask() bool {
	return r == RoleSuper || r == RoleAdmin || r == RoleMember
}

type TaskStatus string

const (
	StatusPendingReview  TaskStatus = "pending_review"
	StatusRevisionNeeded TaskStatus = "revision_needed"
	StatusScheduled      TaskStatus = "scheduled"
	StatusOpen           TaskStatus = "open"
	StatusClaimed        TaskStatus = "claimed"
	StatusWaitingReview  TaskStatus = "waiting_review"
	StatusSubmissionFix  TaskStatus = "submission_fix"
	StatusCompleted      TaskStatus = "completed"
	StatusVoided         TaskStatus = "voided"
)

var ValidStatuses = map[TaskStatus]bool{
	StatusPendingReview: true, StatusRevisionNeeded: true, StatusScheduled: true,
	StatusOpen: true, StatusClaimed: true, StatusWaitingReview: true,
	StatusSubmissionFix: true, StatusCompleted: true, StatusVoided: true,
}

type User struct {
	ID                 string    `json:"id"`
	Username           string    `json:"username"`
	DisplayName        string    `json:"display_name"`
	Email              string    `json:"email"`
	Department         string    `json:"department"`
	Role               Role      `json:"role"`
	MustChangePassword bool      `json:"must_change_password"`
	Active             bool      `json:"active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type UserWithPassword struct {
	User
	PasswordHash string
}

type Task struct {
	ID               string     `json:"id"`
	Code             string     `json:"code"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Points           int        `json:"points"`
	Department       string     `json:"department"`
	Status           TaskStatus `json:"status"`
	AssigneeID       string     `json:"assignee_id,omitempty"`
	AssigneeUsername string     `json:"assignee_username,omitempty"`
	AssigneeName     string     `json:"assignee_name,omitempty"`
	Feedback         string     `json:"feedback,omitempty"`
	MaterialPath     string     `json:"-"`
	MaterialName     string     `json:"material_name,omitempty"`
	HasMaterial      bool       `json:"has_material"`
	AuditComment     string     `json:"audit_comment,omitempty"`
	AuditBy          string     `json:"audit_by,omitempty"`
	ScheduledAt      *time.Time `json:"scheduled_at,omitempty"`
	ClaimDeadline    *time.Time `json:"claim_deadline,omitempty"`
	WeekKey          string     `json:"week_key"`
	CreatedByID      string     `json:"created_by_id"`
	CreatedByName    string     `json:"created_by_name"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	Version          int64      `json:"version"`
	PreferenceCount  int        `json:"preference_count"`
}

type PublicTask struct {
	ID              string     `json:"id"`
	Code            string     `json:"code"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Points          int        `json:"points"`
	Department      string     `json:"department"`
	Status          TaskStatus `json:"status"`
	AssigneeName    string     `json:"assignee_name,omitempty"`
	ScheduledAt     *time.Time `json:"scheduled_at,omitempty"`
	ClaimDeadline   *time.Time `json:"claim_deadline,omitempty"`
	WeekKey         string     `json:"week_key"`
	CreatedAt       time.Time  `json:"created_at"`
	PreferenceCount int        `json:"preference_count"`
}

type TaskEvent struct {
	ID         string         `json:"id"`
	TaskID     string         `json:"task_id"`
	ActorID    string         `json:"actor_id,omitempty"`
	ActorName  string         `json:"actor_name,omitempty"`
	EventType  string         `json:"event_type"`
	FromStatus TaskStatus     `json:"from_status,omitempty"`
	ToStatus   TaskStatus     `json:"to_status,omitempty"`
	Comment    string         `json:"comment,omitempty"`
	Metadata   map[string]any `json:"metadata"`
	CreatedAt  time.Time      `json:"created_at"`
}

type Preference struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	TaskID      string    `json:"task_id"`
	TaskCode    string    `json:"task_code"`
	TaskTitle   string    `json:"task_title"`
	WeekKey     string    `json:"week_key"`
	Rank        int       `json:"rank"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskFilter struct {
	WeekKey     string
	Status      TaskStatus
	Department  string
	Search      string
	AssigneeID  string
	CreatedByID string
	Page        int
	PageSize    int
}

type TaskPage struct {
	Items      []Task `json:"items"`
	Total      int64  `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalPages int    `json:"total_pages"`
}

type DashboardStats struct {
	Open          int64 `json:"open"`
	Claimed       int64 `json:"claimed"`
	WaitingReview int64 `json:"waiting_review"`
	CompletedWeek int64 `json:"completed_week"`
}

type PublicSettings struct {
	Enabled          bool `json:"enabled"`
	PasswordRequired bool `json:"password_required"`
	MaxPreferences   int  `json:"max_preferences"`
}

var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidTransition = errors.New("invalid task transition")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrPasswordChange    = errors.New("password change required")
)
