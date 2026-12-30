package user

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
)

func TestCreateUser(t *testing.T) {
	t.Parallel()

	const query = `
		INSERT INTO public.users (login, password_hash)
		VALUES ($1, $2)
		RETURNING users.id AS "users.id";
	`

	login := "test_user"
	passwordHash := "hashed_password"

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedID := int64(1)

		mock.ExpectQuery(query).
			WithArgs(login, passwordHash).
			WillReturnRows(
				sqlmock.NewRows([]string{"users.id"}).
					AddRow(expectedID),
			)

		userID, err := repository.CreateUser(ctx, login, passwordHash)

		require.NoError(t, err)
		require.Equal(t, expectedID, userID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("user already exists", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(login, passwordHash).
			WillReturnError(&pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_login_key",
			})

		userID, err := repository.CreateUser(ctx, login, passwordHash)

		require.ErrorIs(t, err, entities.ErrUserAlreadyExists)
		require.Zero(t, userID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("another unique constraint violation", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := &pgconn.PgError{
			Code:           "23505",
			ConstraintName: "users_pkey",
		}

		mock.ExpectQuery(query).
			WithArgs(login, passwordHash).
			WillReturnError(expectedErr)

		userID, err := repository.CreateUser(ctx, login, passwordHash)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "create user:")
		require.NotErrorIs(t, err, entities.ErrUserAlreadyExists)
		require.Zero(t, userID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("database error")

		mock.ExpectQuery(query).
			WithArgs(login, passwordHash).
			WillReturnError(expectedErr)

		userID, err := repository.CreateUser(ctx, login, passwordHash)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create user: database error")
		require.Zero(t, userID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(login, passwordHash).
			WillReturnRows(
				sqlmock.NewRows([]string{"users.id"}).
					AddRow("invalid_id"),
			)

		userID, err := repository.CreateUser(ctx, login, passwordHash)

		require.ErrorContains(t, err, "create user:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, userID)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetUserByLogin(t *testing.T) {
	t.Parallel()

	query := `
		SELECT users.id AS "users.id",
		       users.login AS "users.login",
		       users.password_hash AS "users.password_hash"
		FROM public.users
		WHERE users.login = $1::text;
	`

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)
		ctx := t.Context()

		login := "test_user"

		expectedUser := entities.User{
			ID:           1,
			Login:        login,
			PasswordHash: "password_hash",
		}

		rows := sqlmock.NewRows([]string{
			"users.id",
			"users.login",
			"users.password_hash",
		}).AddRow(
			expectedUser.ID,
			expectedUser.Login,
			expectedUser.PasswordHash,
		)

		mock.ExpectQuery(query).
			WithArgs(login).
			WillReturnRows(rows)

		user, err := repository.GetUserByLogin(ctx, login)

		require.NoError(t, err)
		require.Equal(t, expectedUser, user)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("user_not_found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)
		ctx := t.Context()

		login := "unknown_user"

		mock.ExpectQuery(query).
			WithArgs(login).
			WillReturnError(sql.ErrNoRows)

		user, err := repository.GetUserByLogin(ctx, login)

		require.ErrorIs(t, err, entities.ErrUserNotFound)
		require.Zero(t, user)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query_error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)
		ctx := t.Context()

		login := "test_user"
		expectedErr := errors.New("database error")

		mock.ExpectQuery(query).
			WithArgs(login).
			WillReturnError(expectedErr)

		user, err := repository.GetUserByLogin(ctx, login)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "get user by login: database error")
		require.Zero(t, user)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan_error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)
		ctx := t.Context()

		login := "test_user"

		rows := sqlmock.NewRows([]string{
			"users.id",
			"users.login",
			"users.password_hash",
		}).AddRow(
			"invalid_id",
			login,
			"password_hash",
		)

		mock.ExpectQuery(query).
			WithArgs(login).
			WillReturnRows(rows)

		user, err := repository.GetUserByLogin(ctx, login)

		require.Error(t, err)
		require.ErrorContains(t, err, "get user by login")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, user)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUpdateLastLoginAt(t *testing.T) {
	t.Parallel()

	query := `
		UPDATE public.users
		SET last_login_at = NOW()
		WHERE users.id = $1::bigint;
	`

	userID := int64(1)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(userID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err = repository.UpdateLastLoginAt(t.Context(), userID)

		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("user_not_found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(userID).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err = repository.UpdateLastLoginAt(t.Context(), userID)

		require.ErrorIs(t, err, entities.ErrUserNotFound)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query_error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)
		expectedErr := errors.New("database error")

		mock.ExpectExec(query).
			WithArgs(userID).
			WillReturnError(expectedErr)

		err = repository.UpdateLastLoginAt(t.Context(), userID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "update last login at: database error")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows_affected_error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)
		expectedErr := errors.New("rows affected error")

		mock.ExpectExec(query).
			WithArgs(userID).
			WillReturnResult(sqlmock.NewErrorResult(expectedErr))

		err = repository.UpdateLastLoginAt(t.Context(), userID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "get rows affected: rows affected error")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
