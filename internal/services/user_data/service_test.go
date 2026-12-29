package userdata

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/services/user_data/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestCreateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	encryptedData := []byte("encrypted-data")
	binaryData := []byte("encrypted-binary-data")
	nonce := make([]byte, nonceSize)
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
