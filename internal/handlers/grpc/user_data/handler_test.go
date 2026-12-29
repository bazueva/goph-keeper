package userdata

import (
	"errors"
	"testing"
	"time"

	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/user_data/mocks"
	"github.com/bazueva/goph-keeper/proto"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCreateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	createdAt := time.Now().UTC()

	encryptedData := []byte("encrypted-data")
	binaryData := []byte("encrypted-binary-data")
	nonce := make([]byte, 12)

	successTests := []struct {
		name         string
		requestType  proto.UserDataType
		expectedType entities.UserDataType
		binaryData   []byte
	}{
		{
			name:         "credentials success",
			requestType:  proto.UserDataType_USER_DATA_TYPE_CREDENTIALS,
			expectedType: entities.UserDataTypeCredentials,
		},
		{
			name:         "text success",
			requestType:  proto.UserDataType_USER_DATA_TYPE_TEXT,
			expectedType: entities.UserDataTypeText,
		},
		{
			name:         "binary success",
			requestType:  proto.UserDataType_USER_DATA_TYPE_BINARY,
			expectedType: entities.UserDataTypeBinary,
			binaryData:   binaryData,
		},
		{
			name:         "card success",
			requestType:  proto.UserDataType_USER_DATA_TYPE_CARD,
			expectedType: entities.UserDataTypeCard,
		},
	}

	for _, tt := range successTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := authcontext.WithAuthData(
				t.Context(),
				authcontext.AuthData{
					UserID: userID,
				},
			)

			application := mocks.NewApplication(t)
			handler := NewHandler(application)

			application.EXPECT().
				CreateUserData(
					ctx,
					userID,
					tt.expectedType,
					encryptedData,
					nonce,
					tt.binaryData,
				).
				Return(entities.UserData{
					ID:        dataID,
					Version:   1,
					CreatedAt: createdAt,
				}, nil)

			response, err := handler.CreateUserData(
				ctx,
				&proto.CreateUserDataRequest{
					Type:          tt.requestType,
					EncryptedData: encryptedData,
					Nonce:         nonce,
					BinaryData:    tt.binaryData,
				},
			)

			require.NoError(t, err)
			require.Equal(t, &proto.CreateUserDataResponse{
				UserDataId: dataID.String(),
				Version:    1,
				CreatedAt:  timestamppb.New(createdAt),
			}, response)
		})
	}

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.CreateUserData(
			t.Context(),
			&proto.CreateUserDataRequest{
				Type:          proto.UserDataType_USER_DATA_TYPE_TEXT,
				EncryptedData: encryptedData,
				Nonce:         nonce,
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "CreateUserData", 0)
	})

	t.Run("invalid data type", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.CreateUserData(
			ctx,
			&proto.CreateUserDataRequest{
				Type:          proto.UserDataType_USER_DATA_TYPE_UNSPECIFIED,
				EncryptedData: encryptedData,
				Nonce:         nonce,
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataType)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "CreateUserData", 0)
	})

	errorTests := []struct {
		name           string
		applicationErr error
		binaryData     []byte
	}{
		{
			name:           "invalid data type error",
			applicationErr: entities.ErrInvalidUserDataType,
		},
		{
			name:           "invalid encrypted data",
			applicationErr: entities.ErrInvalidEncryptedData,
		},
		{
			name:           "invalid nonce",
			applicationErr: entities.ErrInvalidNonce,
		},
		{
			name:           "invalid binary data",
			applicationErr: entities.ErrInvalidBinaryData,
			binaryData:     binaryData,
		},
		{
			name:           "user data too large",
			applicationErr: entities.ErrUserDataTooLarge,
		},
		{
			name:           "vault not found",
			applicationErr: entities.ErrVaultNotFound,
		},
		{
			name:           "internal error",
			applicationErr: errors.New("database error"),
		},
	}

	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := authcontext.WithAuthData(
				t.Context(),
				authcontext.AuthData{
					UserID: userID,
				},
			)

			application := mocks.NewApplication(t)
			handler := NewHandler(application)

			application.EXPECT().
				CreateUserData(
					ctx,
					userID,
					entities.UserDataTypeText,
					encryptedData,
					nonce,
					tt.binaryData,
				).
				Return(entities.UserData{}, tt.applicationErr)

			response, err := handler.CreateUserData(
				ctx,
				&proto.CreateUserDataRequest{
					Type:          proto.UserDataType_USER_DATA_TYPE_TEXT,
					EncryptedData: encryptedData,
					Nonce:         nonce,
					BinaryData:    tt.binaryData,
				},
			)

			require.ErrorIs(t, err, tt.applicationErr)
			require.Nil(t, response)
		})
	}
}

func TestGetUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()

	encryptedData := []byte("encrypted-data")
	nonce := make([]byte, 12)

	createdAt := time.Now().UTC()
	updatedAt := createdAt.Add(time.Hour)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		binaryData := []byte("encrypted-binary-data")

		tests := []struct {
			name         string
			dataType     entities.UserDataType
			expectedType proto.UserDataType
			binaryData   []byte
		}{
			{
				name:         "credentials",
				dataType:     entities.UserDataTypeCredentials,
				expectedType: proto.UserDataType_USER_DATA_TYPE_CREDENTIALS,
			},
			{
				name:         "text",
				dataType:     entities.UserDataTypeText,
				expectedType: proto.UserDataType_USER_DATA_TYPE_TEXT,
			},
			{
				name:         "binary",
				dataType:     entities.UserDataTypeBinary,
				expectedType: proto.UserDataType_USER_DATA_TYPE_BINARY,
				binaryData:   binaryData,
			},
			{
				name:         "card",
				dataType:     entities.UserDataTypeCard,
				expectedType: proto.UserDataType_USER_DATA_TYPE_CARD,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				ctx := authcontext.WithAuthData(
					t.Context(),
					authcontext.AuthData{
						UserID: userID,
					},
				)

				application := mocks.NewApplication(t)
				handler := NewHandler(application)

				application.EXPECT().
					GetUserData(ctx, userID, dataID).
					Return(entities.UserData{
						ID:            dataID,
						UserID:        userID,
						Type:          tt.dataType,
						EncryptedData: encryptedData,
						Nonce:         nonce,
						Version:       1,
						CreatedAt:     createdAt,
						UpdatedAt:     updatedAt,
						BinaryData:    tt.binaryData,
					}, nil)

				response, err := handler.GetUserData(
					ctx,
					&proto.GetUserDataRequest{
						UserDataId: dataID.String(),
					},
				)

				require.NoError(t, err)
				require.Equal(t, &proto.GetUserDataResponse{
					UserDataId:    dataID.String(),
					Type:          tt.expectedType,
					EncryptedData: encryptedData,
					Nonce:         nonce,
					Version:       1,
					CreatedAt:     timestamppb.New(createdAt),
					UpdatedAt:     timestamppb.New(updatedAt),
					BinaryData:    tt.binaryData,
				}, response)
			})
		}
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.GetUserData(
			t.Context(),
			&proto.GetUserDataRequest{
				UserDataId: dataID.String(),
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "GetUserData", 0)
	})

	t.Run("invalid user data id", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.GetUserData(
			ctx,
			&proto.GetUserDataRequest{
				UserDataId: "invalid-uuid",
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataID)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "GetUserData", 0)
	})

	t.Run("zero user data id", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.GetUserData(
			ctx,
			&proto.GetUserDataRequest{
				UserDataId: uuid.Nil.String(),
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataID)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "GetUserData", 0)
	})

	t.Run("user data not found", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			GetUserData(ctx, userID, dataID).
			Return(
				entities.UserData{},
				entities.ErrUserDataNotFound,
			)

		response, err := handler.GetUserData(
			ctx,
			&proto.GetUserDataRequest{
				UserDataId: dataID.String(),
			},
		)

		require.ErrorIs(t, err, entities.ErrUserDataNotFound)
		require.Nil(t, response)
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		expectedErr := errors.New("database error")

		application.EXPECT().
			GetUserData(ctx, userID, dataID).
			Return(
				entities.UserData{},
				expectedErr,
			)

		response, err := handler.GetUserData(
			ctx,
			&proto.GetUserDataRequest{
				UserDataId: dataID.String(),
			},
		)

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, response)
	})

	t.Run("unknown user data type", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			GetUserData(ctx, userID, dataID).
			Return(entities.UserData{
				ID:     dataID,
				UserID: userID,
				Type:   entities.UserDataType("unknown"),
			}, nil)

		response, err := handler.GetUserData(
			ctx,
			&proto.GetUserDataRequest{
				UserDataId: dataID.String(),
			},
		)

		require.ErrorContains(t, err, "unknown user data type")
		require.Nil(t, response)
	})
}
