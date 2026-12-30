package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/repository/session/queries"
	"github.com/google/uuid"
)

type repository struct {
	db *sql.DB
}

// CreateSession сохраняет новую сессию пользователя.
func (r *repository) CreateSession(
	ctx context.Context,
	session entities.Session,
) error {
	querySQL, args := queries.CreateSession(session).Sql()

	if _, err := r.db.ExecContext(ctx, querySQL, args...); err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

// GetActiveSession возвращает активную сессию по её идентификатору.
func (r *repository) GetActiveSession(
	ctx context.Context,
	sessionID uuid.UUID,
) (entities.Session, error) {
	querySQL, args := queries.GetActiveSession(sessionID).Sql()

	var session entities.Session

	err := r.db.QueryRowContext(ctx, querySQL, args...).Scan(
		&session.ID,
		&session.UserID,
		&session.CreatedAt,
		&session.UpdatedAt,
		&session.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.Session{}, entities.ErrSessionNotFound
	}
	if err != nil {
		return entities.Session{}, fmt.Errorf("get active session: %w", err)
	}

	return session, nil
}

// RefreshSession обновляет Refresh Token и продлевает срок действия сессии.
func (r *repository) RefreshSession(
	ctx context.Context,
	oldTokenHash []byte,
	newTokenHash []byte,
	expiresAt time.Time,
) (entities.Session, error) {
	querySQL, args := queries.RefreshSession(
		oldTokenHash,
		newTokenHash,
		expiresAt,
	).Sql()

	var session entities.Session

	err := r.db.QueryRowContext(ctx, querySQL, args...).Scan(
		&session.ID,
		&session.UserID,
		&session.CreatedAt,
		&session.UpdatedAt,
		&session.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.Session{}, entities.ErrSessionNotFound
	}
	if err != nil {
		return entities.Session{}, fmt.Errorf("refresh session: %w", err)
	}

	return session, nil
}

// DeleteSession удаляет сессию пользователя.
func (r *repository) DeleteSession(
	ctx context.Context,
	sessionID uuid.UUID,
) error {
	querySQL, args := queries.DeleteSession(sessionID).Sql()

	result, err := r.db.ExecContext(ctx, querySQL, args...)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	if affected == 0 {
		return entities.ErrSessionNotFound
	}

	return nil
}

// NewRepository создаёт репозиторий сессий пользователей.
func NewRepository(db *sql.DB) *repository {
	return &repository{
		db: db,
	}
}
