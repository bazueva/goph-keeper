package userdata

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	query := `
		INSERT INTO public.user_data (user_id, type, encrypted_data, nonce, file_path)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING user_data.id AS "user_data.id",
		          user_data.version AS "user_data.version",
		          user_data.created_at AS "user_data.created_at",
		          user_data.updated_at AS "user_data.updated_at";
	`

	columns := []string{
		"user_data.id",
		"user_data.version",
		"user_data.created_at",
		"user_data.updated_at",
	}

	userID := int64(1)
	dataID := uuid.New()
	version := uint32(1)
	now := time.Now().UTC()

	data := entities.UserData{
		UserID:        userID,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: []byte("encrypted-data"),
		Nonce:         make([]byte, 12),
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedData := data
		expectedData.ID = dataID
		expectedData.Version = version
		expectedData.CreatedAt = now
		expectedData.UpdatedAt = now

		mock.ExpectQuery(query).
			WithArgs(
				data.UserID,
				string(data.Type),
				data.EncryptedData,
				data.Nonce,
				nil,
			).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					dataID,
					version,
					now,
					now,
				),
			)

		result, err := repository.Create(t.Context(), data)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("binary data success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		filePath := "files/encrypted-file.bin"

		binaryData := entities.UserData{
			UserID:   userID,
			Type:     entities.UserDataTypeBinary,
			Nonce:    make([]byte, 12),
			FilePath: &filePath,
		}

		expectedData := binaryData
		expectedData.ID = dataID
		expectedData.Version = version
		expectedData.CreatedAt = now
		expectedData.UpdatedAt = now

		mock.ExpectQuery(query).
			WithArgs(
				binaryData.UserID,
				string(binaryData.Type),
				nil,
				binaryData.Nonce,
				filePath,
			).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					dataID,
					version,
					now,
					now,
				),
			)

		result, err := repository.Create(t.Context(), binaryData)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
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
			WithArgs(
				data.UserID,
				string(data.Type),
				data.EncryptedData,
				data.Nonce,
				nil,
			).
			WillReturnError(expectedErr)

		result, err := repository.Create(t.Context(), data)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create user data: database error")
		require.Zero(t, result)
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
			WithArgs(
				data.UserID,
				string(data.Type),
				data.EncryptedData,
				data.Nonce,
				nil,
			).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					"invalid_uuid",
					version,
					now,
					now,
				),
			)

		result, err := repository.Create(t.Context(), data)

		require.ErrorContains(t, err, "create user data:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetByID(t *testing.T) {
	t.Parallel()

	query := `
		SELECT user_data.id AS "user_data.id",
		       user_data.user_id AS "user_data.user_id",
		       user_data.type AS "user_data.type",
		       user_data.encrypted_data AS "user_data.encrypted_data",
		       user_data.nonce AS "user_data.nonce",
		       user_data.file_path AS "user_data.file_path",
		       user_data.version AS "user_data.version",
		       user_data.created_at AS "user_data.created_at",
		       user_data.updated_at AS "user_data.updated_at"
		FROM public.user_data
		WHERE (user_data.id = $1::uuid)
		  AND (user_data.user_id = $2::bigint);
	`

	columns := []string{
		"user_data.id",
		"user_data.user_id",
		"user_data.type",
		"user_data.encrypted_data",
		"user_data.nonce",
		"user_data.file_path",
		"user_data.version",
		"user_data.created_at",
		"user_data.updated_at",
	}

	userID := int64(1)
	dataID := uuid.New()
	now := time.Now().UTC()

	expectedData := entities.UserData{
		ID:            dataID,
		UserID:        userID,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: []byte("encrypted-data"),
		Nonce:         make([]byte, 12),
		Version:       1,
		CreatedAt:     now,
		UpdatedAt:     now,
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
			WithArgs(dataID, userID).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					expectedData.ID,
					expectedData.UserID,
					string(expectedData.Type),
					expectedData.EncryptedData,
					expectedData.Nonce,
					nil,
					expectedData.Version,
					expectedData.CreatedAt,
					expectedData.UpdatedAt,
				),
			)

		result, err := repository.GetByID(
			t.Context(),
			userID,
			dataID,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("binary data success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		filePath := "encrypted-file.bin"

		binaryData := expectedData
		binaryData.Type = entities.UserDataTypeBinary
		binaryData.EncryptedData = nil
		binaryData.FilePath = &filePath

		mock.ExpectQuery(query).
			WithArgs(dataID, userID).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					binaryData.ID,
					binaryData.UserID,
					string(binaryData.Type),
					nil,
					binaryData.Nonce,
					filePath,
					binaryData.Version,
					binaryData.CreatedAt,
					binaryData.UpdatedAt,
				),
			)

		result, err := repository.GetByID(
			t.Context(),
			userID,
			dataID,
		)

		require.NoError(t, err)
		require.Equal(t, binaryData, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("user data not found", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(dataID, userID).
			WillReturnError(sql.ErrNoRows)

		result, err := repository.GetByID(
			t.Context(),
			userID,
			dataID,
		)

		require.ErrorIs(t, err, entities.ErrUserDataNotFound)
		require.Zero(t, result)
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
			WithArgs(dataID, userID).
			WillReturnError(expectedErr)

		result, err := repository.GetByID(
			t.Context(),
			userID,
			dataID,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "get user data by id: database error")
		require.Zero(t, result)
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
			WithArgs(dataID, userID).
			WillReturnRows(
				sqlmock.NewRows(columns).AddRow(
					"invalid_uuid",
					expectedData.UserID,
					string(expectedData.Type),
					expectedData.EncryptedData,
					expectedData.Nonce,
					nil,
					expectedData.Version,
					expectedData.CreatedAt,
					expectedData.UpdatedAt,
				),
			)

		result, err := repository.GetByID(
			t.Context(),
			userID,
			dataID,
		)

		require.ErrorContains(t, err, "get user data by id:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
