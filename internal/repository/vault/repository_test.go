package vault

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	query := `
		INSERT INTO public.vaults (user_id, encrypted_key, salt, argon_time, argon_memory, argon_threads, argon_key_len)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING vaults.id AS "vaults.id",
		          vaults.created_at AS "vaults.created_at",
		          vaults.updated_at AS "vaults.updated_at";
	`

	vault := entities.Vault{
		UserID:       1,
		EncryptedKey: []byte("encrypted-key"),
		Salt:         []byte("1234567890123456"),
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

		expectedVault := vault
		expectedVault.ID = uuid.New()
		expectedVault.CreatedAt = time.Now().UTC()
		expectedVault.UpdatedAt = time.Now().UTC()

		mock.ExpectQuery(query).
			WithArgs(
				vault.UserID,
				vault.EncryptedKey,
				vault.Salt,
				vault.ArgonTime,
				vault.ArgonMemory,
				vault.ArgonThreads,
				vault.ArgonKeyLen,
			).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"vaults.id",
					"vaults.created_at",
					"vaults.updated_at",
				}).AddRow(
					expectedVault.ID.String(),
					expectedVault.CreatedAt,
					expectedVault.UpdatedAt,
				),
			)

		result, err := repository.Create(ctx, vault)

		require.NoError(t, err)
		require.Equal(t, expectedVault, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("vault already exists", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(
				vault.UserID,
				vault.EncryptedKey,
				vault.Salt,
				vault.ArgonTime,
				vault.ArgonMemory,
				vault.ArgonThreads,
				vault.ArgonKeyLen,
			).
			WillReturnError(&pgconn.PgError{
				Code:           "23505",
				ConstraintName: "vaults_user_id_key",
			})

		result, err := repository.Create(ctx, vault)

		require.ErrorIs(t, err, entities.ErrVaultAlreadyExists)
		require.Empty(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("another unique constraint violation", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := &pgconn.PgError{
			Code:           "23505",
			ConstraintName: "vaults_pkey",
		}

		mock.ExpectQuery(query).
			WithArgs(
				vault.UserID,
				vault.EncryptedKey,
				vault.Salt,
				vault.ArgonTime,
				vault.ArgonMemory,
				vault.ArgonThreads,
				vault.ArgonKeyLen,
			).
			WillReturnError(expectedErr)

		result, err := repository.Create(ctx, vault)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "create vault:")
		require.NotErrorIs(t, err, entities.ErrVaultAlreadyExists)
		require.Empty(t, result)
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

		mock.ExpectQuery(query).
			WithArgs(
				vault.UserID,
				vault.EncryptedKey,
				vault.Salt,
				vault.ArgonTime,
				vault.ArgonMemory,
				vault.ArgonThreads,
				vault.ArgonKeyLen,
			).
			WillReturnError(expectedErr)

		result, err := repository.Create(ctx, vault)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create vault: database error")
		require.Empty(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(
				vault.UserID,
				vault.EncryptedKey,
				vault.Salt,
				vault.ArgonTime,
				vault.ArgonMemory,
				vault.ArgonThreads,
				vault.ArgonKeyLen,
			).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"vaults.id",
					"vaults.created_at",
					"vaults.updated_at",
				}).AddRow(
					"invalid-uuid",
					time.Now(),
					time.Now(),
				),
			)

		result, err := repository.Create(ctx, vault)

		require.ErrorContains(t, err, "create vault:")
		require.Empty(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetByUserID(t *testing.T) {
	t.Parallel()

	query := `
		SELECT vaults.id AS "vaults.id",
		       vaults.user_id AS "vaults.user_id",
		       vaults.encrypted_key AS "vaults.encrypted_key",
		       vaults.salt AS "vaults.salt",
		       vaults.argon_time AS "vaults.argon_time",
		       vaults.argon_memory AS "vaults.argon_memory",
		       vaults.argon_threads AS "vaults.argon_threads",
		       vaults.argon_key_len AS "vaults.argon_key_len",
		       vaults.created_at AS "vaults.created_at",
		       vaults.updated_at AS "vaults.updated_at"
		FROM public.vaults
		WHERE vaults.user_id = $1::bigint;
	`

	columns := []string{
		"vaults.id",
		"vaults.user_id",
		"vaults.encrypted_key",
		"vaults.salt",
		"vaults.argon_time",
		"vaults.argon_memory",
		"vaults.argon_threads",
		"vaults.argon_key_len",
		"vaults.created_at",
		"vaults.updated_at",
	}

	userID := int64(1)
	now := time.Now().UTC()

	expectedVault := entities.Vault{
		ID:           uuid.New(),
		UserID:       userID,
		EncryptedKey: []byte("encrypted-key"),
		Salt:         []byte("1234567890123456"),
		ArgonTime:    3,
		ArgonMemory:  64 * 1024,
		ArgonThreads: 4,
		ArgonKeyLen:  32,
		CreatedAt:    now,
		UpdatedAt:    now,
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
			WithArgs(userID).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					expectedVault.ID,
					expectedVault.UserID,
					expectedVault.EncryptedKey,
					expectedVault.Salt,
					expectedVault.ArgonTime,
					expectedVault.ArgonMemory,
					expectedVault.ArgonThreads,
					expectedVault.ArgonKeyLen,
					expectedVault.CreatedAt,
					expectedVault.UpdatedAt,
				),
			)

		vault, err := repository.GetByUserID(
			t.Context(),
			userID,
		)

		require.NoError(t, err)
		require.Equal(t, expectedVault, vault)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("vault not found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(userID).
			WillReturnError(sql.ErrNoRows)

		vault, err := repository.GetByUserID(
			t.Context(),
			userID,
		)

		require.ErrorIs(t, err, entities.ErrVaultNotFound)
		require.Zero(t, vault)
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
			WithArgs(userID).
			WillReturnError(expectedErr)

		vault, err := repository.GetByUserID(
			t.Context(),
			userID,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "get vault by user id: database error")
		require.Zero(t, vault)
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
			WithArgs(userID).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					"invalid_uuid",
					expectedVault.UserID,
					expectedVault.EncryptedKey,
					expectedVault.Salt,
					expectedVault.ArgonTime,
					expectedVault.ArgonMemory,
					expectedVault.ArgonThreads,
					expectedVault.ArgonKeyLen,
					expectedVault.CreatedAt,
					expectedVault.UpdatedAt,
				),
			)

		vault, err := repository.GetByUserID(
			t.Context(),
			userID,
		)

		require.ErrorContains(t, err, "get vault by user id:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, vault)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
