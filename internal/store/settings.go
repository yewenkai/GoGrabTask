package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

type publicAccessValue struct {
	Enabled      bool   `json:"enabled"`
	PasswordHash string `json:"password_hash"`
}

func (s *Store) GetPublicAccess(ctx context.Context) (bool, string, error) {
	var body []byte
	err := s.Pool.QueryRow(ctx, `
		SELECT value FROM app_settings WHERE key='public_access'`,
	).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	var value publicAccessValue
	if err := json.Unmarshal(body, &value); err != nil {
		return false, "", err
	}
	return value.Enabled, value.PasswordHash, nil
}

func (s *Store) SetPublicAccess(ctx context.Context, enabled bool, passwordHash, actorID string) error {
	body, err := json.Marshal(publicAccessValue{Enabled: enabled, PasswordHash: passwordHash})
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `
		INSERT INTO app_settings(key, value, updated_by, updated_at)
		VALUES ('public_access', $1, $2, now())
		ON CONFLICT(key) DO UPDATE
		SET value=excluded.value, updated_by=excluded.updated_by, updated_at=now()`,
		body, actorID,
	)
	return err
}
