package userdata

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/pagination"
	"github.com/bazueva/goph-keeper/internal/services/user_data/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestCreateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	encryptedData := make([]byte, 32)
	binaryData := make([]byte, 64)
	nonce := make([]byte, 12)
	filePath := "test.bin"

	dataID := uuid.New()
	now := time.Now().UTC()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		dataTypes := []entities.UserDataType{
			entities.UserDataTypeCredentials,
			entities.UserDataTypeText,
			entities.UserDataTypeCard,
		}

		for _, dataType := range dataTypes {
			t.Run(string(dataType), func(t *testing.T) {
				t.Parallel()

				ctx := t.Context()

				repository := mocks.NewUserDataRepository(t)
				fileStorage := mocks.NewFileStorage(t)

				service := NewService(
					repository,
					fileStorage,
					zap.NewNop(),
				)

				data := entities.UserData{
					UserID:        userID,
					Type:          dataType,
					EncryptedData: encryptedData,
					Nonce:         nonce,
				}

				expectedData := data
				expectedData.ID = dataID
				expectedData.Version = 1
				expectedData.CreatedAt = now
				expectedData.UpdatedAt = now

				repository.EXPECT().
					Create(ctx, data).
					Return(expectedData, nil)

				result, err := service.CreateUserData(
					ctx,
					userID,
					dataType,
					encryptedData,
					nonce,
					nil,
				)

				require.NoError(t, err)
				require.Equal(t, expectedData, result)

				fileStorage.AssertNumberOfCalls(t, "Save", 0)
			})
		}
	})

	t.Run("binary success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		data := entities.UserData{
			UserID:        userID,
			Type:          entities.UserDataTypeBinary,
			EncryptedData: encryptedData,
			Nonce:         nonce,
			FilePath:      &filePath,
		}

		expectedData := data
		expectedData.ID = dataID
		expectedData.Version = 1
		expectedData.CreatedAt = now
		expectedData.UpdatedAt = now

		fileStorage.EXPECT().
			Save(userID, binaryData).
			Return(filePath, nil)

		repository.EXPECT().
			Create(ctx, data).
			Return(expectedData, nil)

		result, err := service.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeBinary,
			encryptedData,
			nonce,
			binaryData,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
	})

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name          string
			dataType      entities.UserDataType
			encryptedData []byte
			nonce         []byte
			binaryData    []byte
			expectedErr   error
		}{
			{
				name:          "invalid data type",
				dataType:      entities.UserDataType("unknown"),
				encryptedData: encryptedData,
				nonce:         nonce,
				expectedErr:   entities.ErrInvalidUserDataType,
			},
			{
				name:        "empty encrypted data",
				dataType:    entities.UserDataTypeText,
				nonce:       nonce,
				expectedErr: entities.ErrInvalidEncryptedData,
			},
			{
				name:          "invalid nonce",
				dataType:      entities.UserDataTypeText,
				encryptedData: encryptedData,
				nonce:         make([]byte, nonceSize-1),
				expectedErr:   entities.ErrInvalidNonce,
			},
			{
				name:          "encrypted data too large",
				dataType:      entities.UserDataTypeText,
				encryptedData: make([]byte, maxUserDataSize+1),
				nonce:         nonce,
				expectedErr:   entities.ErrUserDataTooLarge,
			},
			{
				name:        "empty binary metadata",
				dataType:    entities.UserDataTypeBinary,
				nonce:       nonce,
				binaryData:  binaryData,
				expectedErr: entities.ErrInvalidEncryptedData,
			},
			{
				name:          "binary metadata too large",
				dataType:      entities.UserDataTypeBinary,
				encryptedData: make([]byte, maxUserDataSize+1),
				nonce:         nonce,
				binaryData:    binaryData,
				expectedErr:   entities.ErrUserDataTooLarge,
			},
			{
				name:          "empty binary data",
				dataType:      entities.UserDataTypeBinary,
				encryptedData: encryptedData,
				nonce:         nonce,
				expectedErr:   entities.ErrInvalidBinaryData,
			},
			{
				name:          "binary data too large",
				dataType:      entities.UserDataTypeBinary,
				encryptedData: encryptedData,
				nonce:         nonce,
				binaryData:    make([]byte, maxBinaryDataSize+1),
				expectedErr:   entities.ErrUserDataTooLarge,
			},
			{
				name:          "unexpected binary data",
				dataType:      entities.UserDataTypeText,
				encryptedData: encryptedData,
				nonce:         nonce,
				binaryData:    binaryData,
				expectedErr:   entities.ErrInvalidBinaryData,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				repository := mocks.NewUserDataRepository(t)
				fileStorage := mocks.NewFileStorage(t)

				service := NewService(
					repository,
					fileStorage,
					zap.NewNop(),
				)

				result, err := service.CreateUserData(
					t.Context(),
					userID,
					tt.dataType,
					tt.encryptedData,
					tt.nonce,
					tt.binaryData,
				)

				require.ErrorIs(t, err, tt.expectedErr)
				require.Zero(t, result)

				repository.AssertNumberOfCalls(t, "Create", 0)
				fileStorage.AssertNumberOfCalls(t, "Save", 0)
			})
		}
	})

	t.Run("save binary data error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		expectedErr := errors.New("file storage error")

		fileStorage.EXPECT().
			Save(userID, binaryData).
			Return("", expectedErr)

		result, err := service.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeBinary,
			encryptedData,
			nonce,
			binaryData,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "save binary data: file storage error")
		require.Zero(t, result)

		repository.AssertNumberOfCalls(t, "Create", 0)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		expectedErr := errors.New("database error")

		repository.EXPECT().
			Create(ctx, entities.UserData{
				UserID:        userID,
				Type:          entities.UserDataTypeText,
				EncryptedData: encryptedData,
				Nonce:         nonce,
			}).
			Return(entities.UserData{}, expectedErr)

		result, err := service.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeText,
			encryptedData,
			nonce,
			nil,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create user data: database error")
		require.Zero(t, result)

		fileStorage.AssertNumberOfCalls(t, "Save", 0)
	})

	t.Run("repository error after saving binary data", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		core, logs := observer.New(zap.ErrorLevel)

		service := NewService(
			repository,
			fileStorage,
			zap.New(core),
		)

		expectedErr := errors.New("database error")

		fileStorage.EXPECT().
			Save(userID, binaryData).
			Return(filePath, nil)

		repository.EXPECT().
			Create(ctx, entities.UserData{
				UserID:        userID,
				Type:          entities.UserDataTypeBinary,
				EncryptedData: encryptedData,
				Nonce:         nonce,
				FilePath:      &filePath,
			}).
			Return(entities.UserData{}, expectedErr)

		result, err := service.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeBinary,
			encryptedData,
			nonce,
			binaryData,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create user data: database error")
		require.Zero(t, result)

		require.Equal(t, 1, logs.Len())

		entry := logs.All()[0]

		require.Equal(
			t,
			"Failed to create user data after saving binary file",
			entry.Message,
		)

		fields := entry.ContextMap()

		require.Equal(t, userID, fields["user_id"])
		require.Equal(t, filePath, fields["file_path"])
		require.Equal(t, expectedErr.Error(), fields["error"])
	})
}

func TestGetUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	filePath := "test.bin"

	encryptedData := []byte("encrypted-data")
	binaryData := []byte("encrypted-binary-data")
	nonce := make([]byte, nonceSize)

	now := time.Now().UTC()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		expectedData := entities.UserData{
			ID:            dataID,
			UserID:        userID,
			Type:          entities.UserDataTypeText,
			EncryptedData: encryptedData,
			Nonce:         nonce,
			Version:       1,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		repository.EXPECT().
			GetByID(ctx, userID, dataID).
			Return(expectedData, nil)

		result, err := service.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)

		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("binary success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		data := entities.UserData{
			ID:            dataID,
			UserID:        userID,
			Type:          entities.UserDataTypeBinary,
			EncryptedData: encryptedData,
			Nonce:         nonce,
			FilePath:      &filePath,
			Version:       1,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		expectedData := data
		expectedData.BinaryData = binaryData

		repository.EXPECT().
			GetByID(ctx, userID, dataID).
			Return(data, nil)

		fileStorage.EXPECT().
			Read(userID, filePath).
			Return(binaryData, nil)

		result, err := service.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
	})

	t.Run("user data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		repository.EXPECT().
			GetByID(ctx, userID, dataID).
			Return(
				entities.UserData{},
				entities.ErrUserDataNotFound,
			)

		result, err := service.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.ErrorIs(t, err, entities.ErrUserDataNotFound)
		require.Zero(t, result)

		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		expectedErr := errors.New("database error")

		repository.EXPECT().
			GetByID(ctx, userID, dataID).
			Return(entities.UserData{}, expectedErr)

		result, err := service.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, result)

		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("binary file path is missing", func(t *testing.T) {
		t.Parallel()

		emptyPath := ""

		tests := []struct {
			name     string
			filePath *string
		}{
			{
				name: "nil path",
			},
			{
				name:     "empty path",
				filePath: &emptyPath,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				ctx := t.Context()

				repository := mocks.NewUserDataRepository(t)
				fileStorage := mocks.NewFileStorage(t)

				service := NewService(
					repository,
					fileStorage,
					zap.NewNop(),
				)

				repository.EXPECT().
					GetByID(ctx, userID, dataID).
					Return(entities.UserData{
						ID:            dataID,
						UserID:        userID,
						Type:          entities.UserDataTypeBinary,
						EncryptedData: encryptedData,
						Nonce:         nonce,
						FilePath:      tt.filePath,
					}, nil)

				result, err := service.GetUserData(
					ctx,
					userID,
					dataID,
				)

				require.EqualError(t, err, "binary file path is missing")
				require.Zero(t, result)

				fileStorage.AssertNumberOfCalls(t, "Read", 0)
			})
		}
	})

	t.Run("read binary data error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		expectedErr := errors.New("file storage error")

		repository.EXPECT().
			GetByID(ctx, userID, dataID).
			Return(entities.UserData{
				ID:            dataID,
				UserID:        userID,
				Type:          entities.UserDataTypeBinary,
				EncryptedData: encryptedData,
				Nonce:         nonce,
				FilePath:      &filePath,
			}, nil)

		fileStorage.EXPECT().
			Read(userID, filePath).
			Return(nil, expectedErr)

		result, err := service.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "read binary data: file storage error")
		require.Zero(t, result)
	})
}

func TestListUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	now := time.Now().UTC()

	expectedData := []entities.UserData{
		{
			ID:            uuid.New(),
			UserID:        userID,
			Type:          entities.UserDataTypeCredentials,
			EncryptedData: []byte("encrypted-data"),
			Nonce:         make([]byte, nonceSize),
			Version:       1,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		{
			ID:            uuid.New(),
			UserID:        userID,
			Type:          entities.UserDataTypeBinary,
			EncryptedData: []byte("encrypted-metadata"),
			Nonce:         make([]byte, nonceSize),
			Version:       1,
			CreatedAt:     now.Add(-time.Hour),
			UpdatedAt:     now,
		},
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		p := pagination.NewPagination(2, 20)

		totalItems := uint64(22)

		repository.EXPECT().
			CountUserData(ctx, userID).
			Return(totalItems, nil)

		repository.EXPECT().
			ListUserData(ctx, userID, uint64(20), uint32(20)).
			Return(expectedData, nil)

		result, err := service.ListUserData(
			ctx,
			userID,
			p,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)

		require.Equal(t, totalItems, p.TotalItems())
		require.Equal(t, uint64(2), p.TotalPages())
		require.Equal(t, uint32(2), p.CurrentPage())
		require.Equal(t, uint32(20), p.PerPage())

		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		p := pagination.NewPagination(1, 20)

		repository.EXPECT().
			CountUserData(ctx, userID).
			Return(uint64(0), nil)

		result, err := service.ListUserData(
			ctx,
			userID,
			p,
		)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Empty(t, result)
		require.Zero(t, p.TotalItems())
		require.Zero(t, p.TotalPages())

		repository.AssertNumberOfCalls(t, "ListUserData", 0)
		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("page out of range", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		p := pagination.NewPagination(3, 20)

		totalItems := uint64(40)

		repository.EXPECT().
			CountUserData(ctx, userID).
			Return(totalItems, nil)

		result, err := service.ListUserData(
			ctx,
			userID,
			p,
		)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.Empty(t, result)

		require.Equal(t, totalItems, p.TotalItems())
		require.Equal(t, uint64(2), p.TotalPages())
		require.Equal(t, uint32(3), p.CurrentPage())

		repository.AssertNumberOfCalls(t, "ListUserData", 0)
		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("count user data error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		p := pagination.NewPagination(1, 20)

		expectedErr := errors.New("database error")

		repository.EXPECT().
			CountUserData(ctx, userID).
			Return(uint64(0), expectedErr)

		result, err := service.ListUserData(
			ctx,
			userID,
			p,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, result)
		require.Zero(t, p.TotalItems())

		repository.AssertNumberOfCalls(t, "ListUserData", 0)
		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})

	t.Run("list user data error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		p := pagination.NewPagination(1, 20)

		totalItems := uint64(25)
		expectedErr := errors.New("database error")

		repository.EXPECT().
			CountUserData(ctx, userID).
			Return(totalItems, nil)

		repository.EXPECT().
			ListUserData(ctx, userID, uint64(0), uint32(20)).
			Return(nil, expectedErr)

		result, err := service.ListUserData(
			ctx,
			userID,
			p,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, result)
		require.Equal(t, totalItems, p.TotalItems())

		fileStorage.AssertNumberOfCalls(t, "Read", 0)
	})
}

func TestUpdateUserDataValidation(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	version := uint32(1)

	encryptedData := make([]byte, 32)
	nonce := make([]byte, 12)
	filePath := "123456789.bin"

	tests := []struct {
		name            string
		version         uint32
		data            entities.UserData
		encryptedData   []byte
		nonce           []byte
		binaryData      []byte
		expectedErr     error
		expectedMessage string
	}{
		{
			name:        "invalid version",
			expectedErr: entities.ErrInvalidUserDataVersion,
		},
		{
			name:    "version conflict",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataTypeCredentials,
				Version: 2,
			},
			expectedErr: entities.ErrUserDataVersionConflict,
		},
		{
			name:    "invalid user data type",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataType("unknown"),
				Version: version,
			},
			encryptedData: encryptedData,
			nonce:         nonce,
			expectedErr:   entities.ErrInvalidUserDataType,
		},
		{
			name:    "empty encrypted data",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataTypeCredentials,
				Version: version,
			},
			nonce:       nonce,
			expectedErr: entities.ErrInvalidEncryptedData,
		},
		{
			name:    "encrypted data too large",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataTypeCredentials,
				Version: version,
			},
			encryptedData: make([]byte, maxUserDataSize+1),
			nonce:         nonce,
			expectedErr:   entities.ErrUserDataTooLarge,
		},
		{
			name:    "invalid nonce",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataTypeCredentials,
				Version: version,
			},
			encryptedData: encryptedData,
			nonce:         []byte("invalid"),
			expectedErr:   entities.ErrInvalidNonce,
		},
		{
			name:    "unexpected binary data",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataTypeCredentials,
				Version: version,
			},
			encryptedData: encryptedData,
			nonce:         nonce,
			binaryData:    []byte("binary-data"),
			expectedErr:   entities.ErrInvalidBinaryData,
		},
		{
			name:    "binary data too large",
			version: version,
			data: entities.UserData{
				Type:     entities.UserDataTypeBinary,
				Version:  version,
				FilePath: &filePath,
			},
			encryptedData: encryptedData,
			nonce:         nonce,
			binaryData:    make([]byte, maxBinaryDataSize+1),
			expectedErr:   entities.ErrUserDataTooLarge,
		},
		{
			name:    "binary file path is missing",
			version: version,
			data: entities.UserData{
				Type:    entities.UserDataTypeBinary,
				Version: version,
			},
			encryptedData:   encryptedData,
			nonce:           nonce,
			expectedMessage: "binary file path is missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			repository := mocks.NewUserDataRepository(t)
			fileStorage := mocks.NewFileStorage(t)

			service := NewService(
				repository,
				fileStorage,
				zap.NewNop(),
			)

			req := entities.UpdateUserDataRequest{
				DataID:        dataID,
				Version:       tt.version,
				EncryptedData: tt.encryptedData,
				Nonce:         tt.nonce,
				BinaryData:    tt.binaryData,
			}

			if tt.version != 0 {
				repository.EXPECT().
					GetByID(ctx, userID, dataID).
					Return(tt.data, nil)
			}

			result, err := service.UpdateUserData(
				ctx,
				userID,
				req,
			)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.EqualError(t, err, tt.expectedMessage)
			}

			require.Zero(t, result)

			repository.AssertNumberOfCalls(t, "Update", 0)
			fileStorage.AssertNumberOfCalls(t, "Save", 0)
			fileStorage.AssertNumberOfCalls(t, "Delete", 0)
		})
	}
}

func TestValidateUserDataEncryptedSizes(t *testing.T) {
	t.Parallel()

	encryptedData := make([]byte, 32)
	nonce := make([]byte, 12)

	tests := []struct {
		name          string
		dataType      entities.UserDataType
		encryptedData []byte
		binaryData    []byte
		expectedErr   error
	}{
		{
			name:          "valid encrypted data",
			dataType:      entities.UserDataTypeText,
			encryptedData: make([]byte, 16),
		},
		{
			name:          "encrypted data too short",
			dataType:      entities.UserDataTypeText,
			encryptedData: make([]byte, 15),
			expectedErr:   entities.ErrInvalidEncryptedData,
		},
		{
			name:          "valid binary data",
			dataType:      entities.UserDataTypeBinary,
			encryptedData: encryptedData,
			binaryData:    make([]byte, 28),
		},
		{
			name:          "binary data too short",
			dataType:      entities.UserDataTypeBinary,
			encryptedData: encryptedData,
			binaryData:    make([]byte, 27),
			expectedErr:   entities.ErrInvalidBinaryData,
		},
		{
			name:          "binary data not provided",
			dataType:      entities.UserDataTypeBinary,
			encryptedData: encryptedData,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateUserData(
				tt.dataType,
				tt.encryptedData,
				nonce,
				tt.binaryData,
			)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestUpdateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	version := uint32(1)

	now := time.Now().UTC()

	encryptedData := []byte("updated-encrypted-data")
	nonce := make([]byte, nonceSize)
	binaryData := []byte("updated-binary-data")

	oldFilePath := "old.bin"
	newFilePath := "new.bin"

	databaseErr := errors.New("database error")
	fileStorageErr := errors.New("file storage error")

	credentials := entities.UserData{
		ID:            dataID,
		UserID:        userID,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: []byte("old-encrypted-data"),
		Nonce:         make([]byte, nonceSize),
		Version:       version,
		CreatedAt:     now.Add(-time.Hour),
		UpdatedAt:     now.Add(-time.Hour),
	}

	binary := credentials
	binary.Type = entities.UserDataTypeBinary
	binary.FilePath = &oldFilePath

	t.Run("get user data error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		req := entities.UpdateUserDataRequest{
			DataID:        dataID,
			Version:       version,
			EncryptedData: encryptedData,
			Nonce:         nonce,
		}

		repository.EXPECT().
			GetByID(ctx, userID, dataID).
			Return(
				entities.UserData{},
				entities.ErrUserDataNotFound,
			)

		result, err := service.UpdateUserData(
			ctx,
			userID,
			req,
		)

		require.ErrorIs(t, err, entities.ErrUserDataNotFound)
		require.Zero(t, result)

		repository.AssertNumberOfCalls(t, "Update", 0)
		fileStorage.AssertNumberOfCalls(t, "Save", 0)
		fileStorage.AssertNumberOfCalls(t, "Delete", 0)
	})

	tests := []struct {
		name        string
		data        entities.UserData
		binaryData  []byte
		saveErr     error
		updateErr   error
		deletePath  string
		deleteErr   error
		expectedErr error
	}{
		{
			name: "update credentials",
			data: credentials,
		},
		{
			name: "update binary metadata",
			data: binary,
		},
		{
			name:       "replace binary file",
			data:       binary,
			binaryData: binaryData,
			deletePath: oldFilePath,
		},
		{
			name:        "save binary file error",
			data:        binary,
			binaryData:  binaryData,
			saveErr:     fileStorageErr,
			expectedErr: fileStorageErr,
		},
		{
			name:        "update repository error",
			data:        credentials,
			updateErr:   databaseErr,
			expectedErr: databaseErr,
		},
		{
			name:        "concurrent version conflict",
			data:        credentials,
			updateErr:   entities.ErrUserDataVersionConflict,
			expectedErr: entities.ErrUserDataVersionConflict,
		},
		{
			name:        "version conflict after saving file",
			data:        binary,
			binaryData:  binaryData,
			updateErr:   entities.ErrUserDataVersionConflict,
			deletePath:  newFilePath,
			expectedErr: entities.ErrUserDataVersionConflict,
		},
		{
			name:        "delete new file error",
			data:        binary,
			binaryData:  binaryData,
			updateErr:   entities.ErrUserDataVersionConflict,
			deletePath:  newFilePath,
			deleteErr:   fileStorageErr,
			expectedErr: entities.ErrUserDataVersionConflict,
		},
		{
			name:        "database error after saving file",
			data:        binary,
			binaryData:  binaryData,
			updateErr:   databaseErr,
			expectedErr: databaseErr,
		},
		{
			name:       "delete old file error",
			data:       binary,
			binaryData: binaryData,
			deletePath: oldFilePath,
			deleteErr:  fileStorageErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			repository := mocks.NewUserDataRepository(t)
			fileStorage := mocks.NewFileStorage(t)

			service := NewService(
				repository,
				fileStorage,
				zap.NewNop(),
			)

			req := entities.UpdateUserDataRequest{
				DataID:        dataID,
				Version:       version,
				EncryptedData: encryptedData,
				Nonce:         nonce,
				BinaryData:    tt.binaryData,
			}

			repository.EXPECT().
				GetByID(ctx, userID, dataID).
				Return(tt.data, nil)

			updatedData := tt.data
			updatedData.EncryptedData = req.EncryptedData
			updatedData.Nonce = req.Nonce

			if len(req.BinaryData) != 0 {
				if tt.saveErr != nil {
					fileStorage.EXPECT().
						Save(userID, req.BinaryData).
						Return("", tt.saveErr)
				} else {
					fileStorage.EXPECT().
						Save(userID, req.BinaryData).
						Return(newFilePath, nil)

					updatedData.FilePath = &newFilePath
				}
			}

			expectedData := updatedData
			expectedData.Version = version + 1
			expectedData.UpdatedAt = now

			if tt.saveErr == nil {
				if tt.updateErr != nil {
					repository.EXPECT().
						Update(ctx, updatedData).
						Return(
							entities.UserData{},
							tt.updateErr,
						)
				} else {
					repository.EXPECT().
						Update(ctx, updatedData).
						Return(expectedData, nil)
				}
			}

			if tt.deletePath != "" {
				fileStorage.EXPECT().
					Delete(userID, tt.deletePath).
					Return(tt.deleteErr)
			}

			result, err := service.UpdateUserData(
				ctx,
				userID,
				req,
			)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.Zero(t, result)
			} else {
				require.NoError(t, err)
				require.Equal(t, expectedData, result)
			}

			if tt.saveErr != nil {
				repository.AssertNumberOfCalls(t, "Update", 0)
			}

			if len(req.BinaryData) == 0 {
				fileStorage.AssertNumberOfCalls(t, "Save", 0)
			}

			if tt.deletePath == "" {
				fileStorage.AssertNumberOfCalls(t, "Delete", 0)
			}
		})
	}
}

func TestDeleteUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	version := uint32(1)

	filePath := "123456789.bin"

	databaseErr := errors.New("database error")
	fileStorageErr := errors.New("file storage error")

	req := entities.DeleteUserDataRequest{
		DataID:  dataID,
		Version: version,
	}

	credentials := entities.UserData{
		ID:      dataID,
		UserID:  userID,
		Type:    entities.UserDataTypeCredentials,
		Version: version,
	}

	binary := credentials
	binary.Type = entities.UserDataTypeBinary
	binary.FilePath = &filePath

	outdatedData := credentials
	outdatedData.Version = version + 1

	binaryWithoutFile := binary
	binaryWithoutFile.FilePath = nil

	t.Run("invalid version", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewUserDataRepository(t)
		fileStorage := mocks.NewFileStorage(t)

		service := NewService(
			repository,
			fileStorage,
			zap.NewNop(),
		)

		err := service.DeleteUserData(
			t.Context(),
			userID,
			entities.DeleteUserDataRequest{
				DataID: dataID,
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataVersion)
	})

	tests := []struct {
		name         string
		data         entities.UserData
		getErr       error
		expectDelete bool
		deleteErr    error
		deletePath   string
		fileErr      error
		expectedErr  error
	}{
		{
			name:         "delete credentials",
			data:         credentials,
			expectDelete: true,
		},
		{
			name:         "delete binary data",
			data:         binary,
			expectDelete: true,
			deletePath:   filePath,
		},
		{
			name:         "delete binary data without file path",
			data:         binaryWithoutFile,
			expectDelete: true,
		},
		{
			name:        "user data not found",
			getErr:      entities.ErrUserDataNotFound,
			expectedErr: entities.ErrUserDataNotFound,
		},
		{
			name:        "get user data error",
			getErr:      databaseErr,
			expectedErr: databaseErr,
		},
		{
			name:        "version conflict",
			data:        outdatedData,
			expectedErr: entities.ErrUserDataVersionConflict,
		},
		{
			name:         "concurrent version conflict",
			data:         binary,
			expectDelete: true,
			deleteErr:    entities.ErrUserDataVersionConflict,
			expectedErr:  entities.ErrUserDataVersionConflict,
		},
		{
			name:         "repository delete error",
			data:         binary,
			expectDelete: true,
			deleteErr:    databaseErr,
			expectedErr:  databaseErr,
		},
		{
			name:         "delete binary file error",
			data:         binary,
			expectDelete: true,
			deletePath:   filePath,
			fileErr:      fileStorageErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			repository := mocks.NewUserDataRepository(t)
			fileStorage := mocks.NewFileStorage(t)

			service := NewService(
				repository,
				fileStorage,
				zap.NewNop(),
			)

			repository.EXPECT().
				GetByID(ctx, userID, dataID).
				Return(tt.data, tt.getErr)

			if tt.expectDelete {
				repository.EXPECT().
					Delete(ctx, userID, dataID, version).
					Return(tt.deleteErr)
			}

			if tt.deletePath != "" {
				fileStorage.EXPECT().
					Delete(userID, tt.deletePath).
					Return(tt.fileErr)
			}

			err := service.DeleteUserData(
				ctx,
				userID,
				req,
			)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
