package session

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
)

func TestCreateSession(t *testing.T) {
	t.Parallel()

	query := `
		INSERT INTO public.sessions (id, user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3, $4);
	`

	session := entities.Session{
		ID:               uuid.New(),
		UserID:           123,
		RefreshTokenHash: make([]byte, 32),
		ExpiresAt:        time.Now().Add(30 * 24 * time.Hour),
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(
				session.ID,
				session.UserID,
				session.RefreshTokenHash,
				session.ExpiresAt,
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err = repository.CreateSession(ctx, session)

		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("database error")

		mock.ExpectExec(query).
			WithArgs(
				session.ID,
				session.UserID,
				session.RefreshTokenHash,
				session.ExpiresAt,
			).
			WillReturnError(expectedErr)

		err = repository.CreateSession(ctx, session)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create session: database error")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetActiveSession(t *testing.T) {
	t.Parallel()

	query := `
		SELECT sessions.id AS "sessions.id",
		       sessions.user_id AS "sessions.user_id",
		       sessions.created_at AS "sessions.created_at",
		       sessions.updated_at AS "sessions.updated_at",
		       sessions.expires_at AS "sessions.expires_at"
		FROM public.sessions
		WHERE (sessions.id = $1::uuid) AND (sessions.expires_at > NOW());`

	sessionID := uuid.New()
	now := time.Now().UTC()

	expectedSession := entities.Session{
		ID:        sessionID,
		UserID:    123,
		CreatedAt: now,
		UpdatedAt: now,
		ExpiresAt: now.Add(30 * 24 * time.Hour),
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(sessionID).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"sessions.id",
					"sessions.user_id",
					"sessions.created_at",
					"sessions.updated_at",
					"sessions.expires_at",
				}).AddRow(
					expectedSession.ID,
					expectedSession.UserID,
					expectedSession.CreatedAt,
					expectedSession.UpdatedAt,
					expectedSession.ExpiresAt,
				),
			)

		session, err := repository.GetActiveSession(t.Context(), sessionID)

		require.NoError(t, err)
		require.Equal(t, expectedSession, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("session not found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(sessionID).
			WillReturnError(sql.ErrNoRows)

		session, err := repository.GetActiveSession(t.Context(), sessionID)

		require.ErrorIs(t, err, entities.ErrSessionNotFound)
		require.Zero(t, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("database error")

		mock.ExpectQuery(query).
			WithArgs(sessionID).
			WillReturnError(expectedErr)

		session, err := repository.GetActiveSession(t.Context(), sessionID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "get active session: database error")
		require.Zero(t, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(sessionID).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"sessions.id",
					"sessions.user_id",
					"sessions.created_at",
					"sessions.updated_at",
					"sessions.expires_at",
				}).AddRow(
					sessionID,
					"invalid_user_id",
					expectedSession.CreatedAt,
					expectedSession.UpdatedAt,
					expectedSession.ExpiresAt,
				),
			)

		session, err := repository.GetActiveSession(t.Context(), sessionID)

		require.ErrorContains(t, err, "get active session:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRefreshSession(t *testing.T) {
	t.Parallel()

	query := `
	UPDATE public.sessions
	SET (refresh_token_hash, expires_at, updated_at) = ($1, $2, NOW())
	WHERE (sessions.refresh_token_hash = $3::bytea) AND (sessions.expires_at > NOW())
	RETURNING sessions.id AS "sessions.id",
	          sessions.user_id AS "sessions.user_id",
	          sessions.created_at AS "sessions.created_at",
	          sessions.updated_at AS "sessions.updated_at",
	          sessions.expires_at AS "sessions.expires_at";
`

	oldTokenHash := make([]byte, 32)
	newTokenHash := make([]byte, 32)
	newTokenHash[0] = 1

	now := time.Now().UTC()
	expiresAt := now.Add(30 * 24 * time.Hour)

	expectedSession := entities.Session{
		ID:        uuid.New(),
		UserID:    123,
		CreatedAt: now.Add(-24 * time.Hour),
		UpdatedAt: now,
		ExpiresAt: expiresAt,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(newTokenHash, expiresAt, oldTokenHash).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"sessions.id",
					"sessions.user_id",
					"sessions.created_at",
					"sessions.updated_at",
					"sessions.expires_at",
				}).AddRow(
					expectedSession.ID,
					expectedSession.UserID,
					expectedSession.CreatedAt,
					expectedSession.UpdatedAt,
					expectedSession.ExpiresAt,
				),
			)

		session, err := repository.RefreshSession(
			t.Context(),
			oldTokenHash,
			newTokenHash,
			expiresAt,
		)

		require.NoError(t, err)
		require.Equal(t, expectedSession, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("session not found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(newTokenHash, expiresAt, oldTokenHash).
			WillReturnError(sql.ErrNoRows)

		session, err := repository.RefreshSession(
			t.Context(),
			oldTokenHash,
			newTokenHash,
			expiresAt,
		)

		require.ErrorIs(t, err, entities.ErrSessionNotFound)
		require.Zero(t, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("database error")

		mock.ExpectQuery(query).
			WithArgs(newTokenHash, expiresAt, oldTokenHash).
			WillReturnError(expectedErr)

		session, err := repository.RefreshSession(
			t.Context(),
			oldTokenHash,
			newTokenHash,
			expiresAt,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "refresh session: database error")
		require.Zero(t, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(newTokenHash, expiresAt, oldTokenHash).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"sessions.id",
					"sessions.user_id",
					"sessions.created_at",
					"sessions.updated_at",
					"sessions.expires_at",
				}).AddRow(
					expectedSession.ID,
					"invalid_user_id",
					expectedSession.CreatedAt,
					expectedSession.UpdatedAt,
					expectedSession.ExpiresAt,
				),
			)

		session, err := repository.RefreshSession(
			t.Context(),
			oldTokenHash,
			newTokenHash,
			expiresAt,
		)

		require.ErrorContains(t, err, "refresh session:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, session)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDeleteSession(t *testing.T) {
	t.Parallel()

	query := `
		DELETE FROM public.sessions
		WHERE sessions.id = $1::uuid;
	`

	sessionID := uuid.New()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(sessionID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err = repository.DeleteSession(t.Context(), sessionID)

		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("session not found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(sessionID).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err = repository.DeleteSession(t.Context(), sessionID)

		require.ErrorIs(t, err, entities.ErrSessionNotFound)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("database error")

		mock.ExpectExec(query).
			WithArgs(sessionID).
			WillReturnError(expectedErr)

		err = repository.DeleteSession(t.Context(), sessionID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "delete session: database error")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows affected error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("rows affected error")

		mock.ExpectExec(query).
			WithArgs(sessionID).
			WillReturnResult(sqlmock.NewErrorResult(expectedErr))

		err = repository.DeleteSession(t.Context(), sessionID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "delete session: rows affected error")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
