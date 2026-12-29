package userdata

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper-proto/proto"
	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/user_data/mocks"
	"github.com/bazueva/goph-keeper/internal/pagination"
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

func TestListUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	now := time.Now().UTC()

	credentials := entities.UserData{
		ID:            uuid.New(),
		UserID:        userID,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: []byte("encrypted-credentials"),
		Nonce:         make([]byte, 12),
		Version:       1,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	binary := entities.UserData{
		ID:            uuid.New(),
		UserID:        userID,
		Type:          entities.UserDataTypeBinary,
		EncryptedData: []byte("encrypted-metadata"),
		Nonce:         make([]byte, 12),
		Version:       2,
		CreatedAt:     now.Add(-time.Hour),
		UpdatedAt:     now,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		p := pagination.NewPagination(2, 20)

		application.EXPECT().
			ListUserData(ctx, userID, p).
			Return([]entities.UserData{
				credentials,
				binary,
			}, nil)

		response, err := handler.ListUserData(
			ctx,
			&proto.ListUserDataRequest{
				Page:    2,
				PerPage: 20,
			},
		)

		require.NoError(t, err)
		require.NotNil(t, response)

		require.Equal(t, []*proto.UserDataListItem{
			{
				UserDataId:    credentials.ID.String(),
				Type:          proto.UserDataType_USER_DATA_TYPE_CREDENTIALS,
				EncryptedData: credentials.EncryptedData,
				Nonce:         credentials.Nonce,
				Version:       credentials.Version,
				CreatedAt:     timestamppb.New(credentials.CreatedAt),
				UpdatedAt:     timestamppb.New(credentials.UpdatedAt),
			},
			{
				UserDataId:    binary.ID.String(),
				Type:          proto.UserDataType_USER_DATA_TYPE_BINARY,
				EncryptedData: binary.EncryptedData,
				Nonce:         binary.Nonce,
				Version:       binary.Version,
				CreatedAt:     timestamppb.New(binary.CreatedAt),
				UpdatedAt:     timestamppb.New(binary.UpdatedAt),
			},
		}, response.GetItems())

		require.EqualValues(t, 2, response.GetPage())
		require.EqualValues(t, 20, response.GetPerPage())
	})

	t.Run("empty list", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		p := pagination.NewPagination(1, 20)

		application.EXPECT().
			ListUserData(ctx, userID, p).
			Return([]entities.UserData{}, nil)

		response, err := handler.ListUserData(
			ctx,
			&proto.ListUserDataRequest{},
		)

		require.NoError(t, err)
		require.NotNil(t, response)
		require.Empty(t, response.GetItems())
		require.EqualValues(t, 1, response.GetPage())
		require.EqualValues(t, 20, response.GetPerPage())
		require.Zero(t, response.GetTotalItems())
		require.Zero(t, response.GetTotalPages())
	})

	t.Run("maximum page size", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		p := pagination.NewPagination(1, 50)

		application.EXPECT().
			ListUserData(ctx, userID, p).
			Return([]entities.UserData{}, nil)

		response, err := handler.ListUserData(
			ctx,
			&proto.ListUserDataRequest{
				Page:    1,
				PerPage: 100,
			},
		)

		require.NoError(t, err)
		require.NotNil(t, response)
		require.EqualValues(t, 1, response.GetPage())
		require.EqualValues(t, 50, response.GetPerPage())
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.ListUserData(
			ctx,
			&proto.ListUserDataRequest{},
		)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "ListUserData", 0)
	})

	t.Run("application error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		p := pagination.NewPagination(1, 20)

		expectedErr := errors.New("database error")

		application.EXPECT().
			ListUserData(ctx, userID, p).
			Return(nil, expectedErr)

		response, err := handler.ListUserData(
			ctx,
			&proto.ListUserDataRequest{},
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

		p := pagination.NewPagination(1, 20)

		application.EXPECT().
			ListUserData(ctx, userID, p).
			Return([]entities.UserData{
				{
					ID:   uuid.New(),
					Type: entities.UserDataType("unknown"),
				},
			}, nil)

		response, err := handler.ListUserData(
			ctx,
			&proto.ListUserDataRequest{},
		)

		require.ErrorContains(t, err, "unknown user data type")
		require.Nil(t, response)
	})
}

func TestUpdateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	now := time.Now().UTC()

	request := &proto.UpdateUserDataRequest{
		UserDataId:    dataID.String(),
		Version:       1,
		EncryptedData: []byte("updated-encrypted-metadata"),
		Nonce:         make([]byte, 12),
		BinaryData:    []byte("updated-binary-data"),
	}

	expectedRequest := entities.UpdateUserDataRequest{
		DataID:        dataID,
		Version:       request.GetVersion(),
		EncryptedData: request.GetEncryptedData(),
		Nonce:         request.GetNonce(),
		BinaryData:    request.GetBinaryData(),
	}

	expectedData := entities.UserData{
		ID:        dataID,
		UserID:    userID,
		Version:   2,
		UpdatedAt: now,
	}

	t.Run("success", func(t *testing.T) {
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
			UpdateUserData(ctx, userID, expectedRequest).
			Return(expectedData, nil)

		response, err := handler.UpdateUserData(ctx, request)

		require.NoError(t, err)
		require.Equal(t, &proto.UpdateUserDataResponse{
			UserDataId: expectedData.ID.String(),
			Version:    expectedData.Version,
			UpdatedAt:  timestamppb.New(expectedData.UpdatedAt),
		}, response)
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.UpdateUserData(ctx, request)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)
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

		invalidRequest := &proto.UpdateUserDataRequest{
			UserDataId:    "invalid-id",
			Version:       request.GetVersion(),
			EncryptedData: request.GetEncryptedData(),
			Nonce:         request.GetNonce(),
			BinaryData:    request.GetBinaryData(),
		}

		response, err := handler.UpdateUserData(ctx, invalidRequest)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataID)
		require.Nil(t, response)
	})

	t.Run("application error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		expectedErr := entities.ErrUserDataVersionConflict

		application.EXPECT().
			UpdateUserData(ctx, userID, expectedRequest).
			Return(entities.UserData{}, expectedErr)

		response, err := handler.UpdateUserData(ctx, request)

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, response)
	})

	t.Run("nil user data id", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.UpdateUserData(
			ctx,
			&proto.UpdateUserDataRequest{
				UserDataId: uuid.Nil.String(),
				Version:    1,
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataID)
		require.Nil(t, response)
	})
}

func TestDeleteUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	version := uint32(1)

	request := &proto.DeleteUserDataRequest{
		UserDataId: dataID.String(),
		Version:    version,
	}

	expectedRequest := entities.DeleteUserDataRequest{
		DataID:  dataID,
		Version: version,
	}

	t.Run("success", func(t *testing.T) {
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
			DeleteUserData(ctx, userID, expectedRequest).
			Return(nil)

		response, err := handler.DeleteUserData(ctx, request)

		require.NoError(t, err)
		require.Equal(t, &proto.DeleteUserDataResponse{}, response)
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.DeleteUserData(ctx, request)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)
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

		invalidRequest := &proto.DeleteUserDataRequest{
			UserDataId: "invalid-id",
			Version:    version,
		}

		response, err := handler.DeleteUserData(
			ctx,
			invalidRequest,
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataID)
		require.Nil(t, response)
	})

	t.Run("application error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(
			t.Context(),
			authcontext.AuthData{
				UserID: userID,
			},
		)

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		expectedErr := entities.ErrUserDataVersionConflict

		application.EXPECT().
			DeleteUserData(ctx, userID, expectedRequest).
			Return(expectedErr)

		response, err := handler.DeleteUserData(ctx, request)

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, response)
	})

	t.Run("nil user data id", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.DeleteUserData(
			ctx,
			&proto.DeleteUserDataRequest{
				UserDataId: uuid.Nil.String(),
				Version:    1,
			},
		)

		require.ErrorIs(t, err, entities.ErrInvalidUserDataID)
		require.Nil(t, response)
	})
}
