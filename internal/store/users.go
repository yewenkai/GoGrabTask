package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/gograbtask/gograbtask/internal/domain"
)

const userColumns = `
	id::text, username, display_name, email, department, role,
	must_change_password, active, created_at, updated_at`

func scanUser(row pgx.Row) (domain.User, error) {
	var user domain.User
	err := row.Scan(
		&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.Department,
		&user.Role, &user.MustChangePassword, &user.Active, &user.CreatedAt, &user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func scanUserWithPassword(row pgx.Row) (domain.UserWithPassword, error) {
	var user domain.UserWithPassword
	err := row.Scan(
		&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.Department,
		&user.Role, &user.MustChangePassword, &user.Active, &user.CreatedAt, &user.UpdatedAt,
		&user.PasswordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.UserWithPassword{}, domain.ErrNotFound
	}
	return user, err
}

func (s *Store) CountUsers(ctx context.Context) (int64, error) {
	var count int64
	err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&count)
	return count, err
}

func (s *Store) CreateUser(
	ctx context.Context,
	username, passwordHash, displayName, email, department string,
	role domain.Role,
	mustChangePassword bool,
) (domain.User, error) {
	user, err := scanUser(s.Pool.QueryRow(ctx, `
		INSERT INTO users (
			username, password_hash, display_name, email, department, role, must_change_password
		) VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING `+userColumns,
		strings.TrimSpace(username), passwordHash, strings.TrimSpace(displayName),
		strings.TrimSpace(email), strings.TrimSpace(department), role, mustChangePassword,
	))
	if err != nil && strings.Contains(err.Error(), "users_username_lower_uq") {
		return domain.User{}, domain.ErrConflict
	}
	return user, err
}

func (s *Store) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	return scanUser(s.Pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id=$1`, id))
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (domain.UserWithPassword, error) {
	return scanUserWithPassword(s.Pool.QueryRow(ctx, `
		SELECT `+userColumns+`, password_hash
		FROM users WHERE lower(username)=lower($1)`,
		strings.TrimSpace(username),
	))
}

func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+userColumns+` FROM users ORDER BY department, role, username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]domain.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *Store) UpdateUser(
	ctx context.Context,
	id, displayName, email, department string,
	role domain.Role,
	active bool,
) (domain.User, error) {
	return scanUser(s.Pool.QueryRow(ctx, `
		UPDATE users
		SET display_name=$2, email=$3, department=$4, role=$5, active=$6, updated_at=now()
		WHERE id=$1
		RETURNING `+userColumns,
		id, strings.TrimSpace(displayName), strings.TrimSpace(email),
		strings.TrimSpace(department), role, active,
	))
}

func (s *Store) SetPassword(ctx context.Context, id, passwordHash string, mustChange bool) error {
	tag, err := s.Pool.Exec(ctx, `
		UPDATE users SET password_hash=$2, must_change_password=$3, updated_at=now()
		WHERE id=$1`,
		id, passwordHash, mustChange,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) DisableUser(ctx context.Context, id string) error {
	tag, err := s.Pool.Exec(ctx, `
		UPDATE users SET active=false, updated_at=now() WHERE id=$1 AND role <> 'super'`,
		id,
	)
	if err != nil {
		return fmt.Errorf("disable user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
