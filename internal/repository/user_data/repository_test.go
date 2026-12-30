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

func TestCountUserData(t *testing.T) {
	t.Parallel()

	query := `
		SELECT COUNT(*)
		FROM public.user_data
		WHERE user_data.user_id = $1::bigint;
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

		expectedCount := uint64(45)

		mock.ExpectQuery(query).
			WithArgs(userID).
			WillReturnRows(
				sqlmock.NewRows([]string{"count"}).
					AddRow(int64(expectedCount)),
			)

		count, err := repository.CountUserData(
			t.Context(),
			userID,
		)

		require.NoError(t, err)
		require.Equal(t, expectedCount, count)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result", func(t *testing.T) {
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
				sqlmock.NewRows([]string{"count"}).
					AddRow(int64(0)),
			)

		count, err := repository.CountUserData(
			t.Context(),
			userID,
		)

		require.NoError(t, err)
		require.Zero(t, count)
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

		count, err := repository.CountUserData(
			t.Context(),
			userID,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "count user data: database error")
		require.Zero(t, count)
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
				sqlmock.NewRows([]string{"count"}).
					AddRow("invalid_count"),
			)

		count, err := repository.CountUserData(
			t.Context(),
			userID,
		)

		require.ErrorContains(t, err, "count user data:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, count)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestListUserData(t *testing.T) {
	t.Parallel()

	query := `
		SELECT user_data.id AS "user_data.id",
		       user_data.type AS "user_data.type",
		       user_data.encrypted_data AS "user_data.encrypted_data",
		       user_data.nonce AS "user_data.nonce",
		       user_data.version AS "user_data.version",
		       user_data.created_at AS "user_data.created_at",
		       user_data.updated_at AS "user_data.updated_at"
		FROM public.user_data
		WHERE user_data.user_id = $1::bigint
		ORDER BY user_data.created_at DESC, user_data.id DESC
		LIMIT $2
		OFFSET $3;
	`

	columns := []string{
		"user_data.id",
		"user_data.type",
		"user_data.encrypted_data",
		"user_data.nonce",
		"user_data.version",
		"user_data.created_at",
		"user_data.updated_at",
	}

	userID := int64(1)
	offset := uint64(20)
	limit := uint32(20)

	now := time.Now().UTC()

	expectedData := []entities.UserData{
		{
			ID:            uuid.New(),
			UserID:        userID,
			Type:          entities.UserDataTypeCredentials,
			EncryptedData: []byte("encrypted-data"),
			Nonce:         make([]byte, 12),
			Version:       1,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		{
			ID:            uuid.New(),
			UserID:        userID,
			Type:          entities.UserDataTypeBinary,
			EncryptedData: []byte("encrypted-metadata"),
			Nonce:         make([]byte, 12),
			Version:       2,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now,
		},
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		rows := sqlmock.NewRows(columns)

		for _, data := range expectedData {
			rows.AddRow(
				data.ID,
				string(data.Type),
				data.EncryptedData,
				data.Nonce,
				data.Version,
				data.CreatedAt,
				data.UpdatedAt,
			)
		}

		mock.ExpectQuery(query).
			WithArgs(userID, int64(limit), int64(offset)).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repository.ListUserData(
			t.Context(),
			userID,
			offset,
			limit,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(userID, int64(limit), int64(offset)).
			WillReturnRows(sqlmock.NewRows(columns)).
			RowsWillBeClosed()

		result, err := repository.ListUserData(
			t.Context(),
			userID,
			offset,
			limit,
		)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Empty(t, result)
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
			WithArgs(userID, int64(limit), int64(offset)).
			WillReturnError(expectedErr)

		result, err := repository.ListUserData(
			t.Context(),
			userID,
			offset,
			limit,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "list user data: database error")
		require.Nil(t, result)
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

		data := expectedData[0]

		mock.ExpectQuery(query).
			WithArgs(userID, int64(limit), int64(offset)).
			WillReturnRows(
				sqlmock.NewRows(columns).
					AddRow(
						"invalid-id",
						string(data.Type),
						data.EncryptedData,
						data.Nonce,
						data.Version,
						data.CreatedAt,
						data.UpdatedAt,
					),
			).
			RowsWillBeClosed()

		result, err := repository.ListUserData(
			t.Context(),
			userID,
			offset,
			limit,
		)

		require.ErrorContains(t, err, "scan user data:")
		require.ErrorContains(t, err, "Scan error")
		require.Nil(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows iterator error", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		expectedErr := errors.New("rows iteration error")

		rows := sqlmock.NewRows(columns)

		for _, data := range expectedData {
			rows.AddRow(
				data.ID,
				string(data.Type),
				data.EncryptedData,
				data.Nonce,
				data.Version,
				data.CreatedAt,
				data.UpdatedAt,
			)
		}

		rows.RowError(1, expectedErr)

		mock.ExpectQuery(query).
			WithArgs(userID, int64(limit), int64(offset)).
			WillReturnRows(rows).
			RowsWillBeClosed()

		result, err := repository.ListUserData(
			t.Context(),
			userID,
			offset,
			limit,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(
			t,
			err,
			"iterate user data: rows iteration error",
		)
		require.Nil(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUpdate(t *testing.T) {
	t.Parallel()

	query := `
		UPDATE public.user_data
		SET (encrypted_data, nonce, file_path, version, updated_at) =
			($1, $2, $3, (user_data.version + $4), NOW())
		WHERE ((user_data.id = $5::uuid)
		  AND (user_data.user_id = $6::bigint))
		  AND (user_data.version = $7::bigint)
		RETURNING user_data.version AS "user_data.version",
				  user_data.updated_at AS "user_data.updated_at";
	`

	now := time.Now().UTC()

	data := entities.UserData{
		ID:            uuid.New(),
		UserID:        1,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: []byte("updated-encrypted-data"),
		Nonce:         make([]byte, 12),
		Version:       1,
		CreatedAt:     now.Add(-time.Hour),
		UpdatedAt:     now.Add(-time.Hour),
	}

	expectedVersion := uint32(2)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(
				data.EncryptedData,
				data.Nonce,
				nil,
				int64(1),
				data.ID,
				data.UserID,
				int64(data.Version),
			).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"user_data.version",
					"user_data.updated_at",
				}).AddRow(
					expectedVersion,
					now,
				),
			)

		result, err := repository.Update(t.Context(), data)

		expectedData := data
		expectedData.Version = expectedVersion
		expectedData.UpdatedAt = now

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("success binary data", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		filePath := "123456789.bin"

		binaryData := data
		binaryData.Type = entities.UserDataTypeBinary
		binaryData.EncryptedData = []byte("updated-encrypted-metadata")
		binaryData.FilePath = &filePath

		mock.ExpectQuery(query).
			WithArgs(
				binaryData.EncryptedData,
				binaryData.Nonce,
				filePath,
				int64(1),
				binaryData.ID,
				binaryData.UserID,
				int64(binaryData.Version),
			).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"user_data.version",
					"user_data.updated_at",
				}).AddRow(
					expectedVersion,
					now,
				),
			)

		result, err := repository.Update(
			t.Context(),
			binaryData,
		)

		expectedData := binaryData
		expectedData.Version = expectedVersion
		expectedData.UpdatedAt = now

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("version conflict", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectQuery(query).
			WithArgs(
				data.EncryptedData,
				data.Nonce,
				nil,
				int64(1),
				data.ID,
				data.UserID,
				int64(data.Version),
			).
			WillReturnError(sql.ErrNoRows)

		result, err := repository.Update(t.Context(), data)

		require.ErrorIs(
			t,
			err,
			entities.ErrUserDataVersionConflict,
		)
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
			WithArgs(
				data.EncryptedData,
				data.Nonce,
				nil,
				int64(1),
				data.ID,
				data.UserID,
				int64(data.Version),
			).
			WillReturnError(expectedErr)

		result, err := repository.Update(t.Context(), data)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "update user data: database error")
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
				data.EncryptedData,
				data.Nonce,
				nil,
				int64(1),
				data.ID,
				data.UserID,
				int64(data.Version),
			).
			WillReturnRows(
				sqlmock.NewRows([]string{
					"user_data.version",
					"user_data.updated_at",
				}).AddRow(
					"invalid_version",
					now,
				),
			)

		result, err := repository.Update(t.Context(), data)

		require.ErrorContains(t, err, "update user data:")
		require.ErrorContains(t, err, "Scan error")
		require.Zero(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDelete(t *testing.T) {
	t.Parallel()

	query := `
        DELETE FROM public.user_data
        WHERE ((user_data.id = $1::uuid)
          AND (user_data.user_id = $2::bigint))
          AND (user_data.version = $3::bigint);
    `

	userID := int64(1)
	dataID := uuid.New()
	version := uint32(1)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(
				dataID,
				userID,
				int64(version),
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err = repository.Delete(
			t.Context(),
			userID,
			dataID,
			version,
		)

		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("version conflict", func(t *testing.T) {
		t.Parallel()

		db, mock, err := sqlmock.New(
			sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
		)
		require.NoError(t, err)
		defer db.Close()

		repository := NewRepository(db)

		mock.ExpectExec(query).
			WithArgs(
				dataID,
				userID,
				int64(version),
			).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err = repository.Delete(
			t.Context(),
			userID,
			dataID,
			version,
		)

		require.ErrorIs(
			t,
			err,
			entities.ErrUserDataVersionConflict,
		)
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
			WithArgs(
				dataID,
				userID,
				int64(version),
			).
			WillReturnError(expectedErr)

		err = repository.Delete(
			t.Context(),
			userID,
			dataID,
			version,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "delete user data: database error")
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
			WithArgs(
				dataID,
				userID,
				int64(version),
			).
			WillReturnResult(sqlmock.NewErrorResult(expectedErr))

		err = repository.Delete(
			t.Context(),
			userID,
			dataID,
			version,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "get rows affected: rows affected error")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
