package app

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper/internal/app/mocks"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/pagination"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestRegisterUser(t *testing.T) {
	t.Parallel()

	userID := int64(123)

	req := entities.RegisterRequest{
		Login:    "test_user",
		Password: "secure_password",
	}

	tokens := entities.TokenPair{
		AccessToken:  "access_token",
		RefreshToken: "refresh_token",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		userService.EXPECT().
			CreateUser(ctx, req.Login, req.Password).
			Return(userID, nil)

		sessionService.EXPECT().
			CreateSession(ctx, userID).
			Return(tokens, nil)

		response, err := application.RegisterUser(ctx, req)

		require.NoError(t, err)
		require.Equal(t, entities.RegisterResponse{
			UserID:       userID,
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		}, response)
	})

	t.Run("create user error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := entities.ErrUserAlreadyExists

		userService.EXPECT().
			CreateUser(ctx, req.Login, req.Password).
			Return(int64(0), expectedErr)

		response, err := application.RegisterUser(ctx, req)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, response)

		sessionService.AssertNumberOfCalls(t, "CreateSession", 0)
	})

	t.Run("create session error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := errors.New("create session error")

		userService.EXPECT().
			CreateUser(ctx, req.Login, req.Password).
			Return(userID, nil)

		sessionService.EXPECT().
			CreateSession(ctx, userID).
			Return(entities.TokenPair{}, expectedErr)

		response, err := application.RegisterUser(ctx, req)

		require.NoError(t, err)
		require.Equal(t, entities.RegisterResponse{
			UserID: userID,
		}, response)
	})
}

func TestLoginUser(t *testing.T) {
	t.Parallel()

	request := entities.LoginRequest{
		Login:    "test_user",
		Password: "secure_password",
	}

	userID := int64(1)

	expectedTokens := entities.TokenPair{
		AccessToken:  "access_token",
		RefreshToken: "refresh_token",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		userService.EXPECT().
			Authenticate(ctx, request.Login, request.Password).
			Return(userID, nil)

		sessionService.EXPECT().
			CreateSession(ctx, userID).
			Return(expectedTokens, nil)

		tokens, err := application.LoginUser(ctx, request)

		require.NoError(t, err)
		require.Equal(t, expectedTokens, tokens)
	})

	t.Run("authentication error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		userService.EXPECT().
			Authenticate(ctx, request.Login, request.Password).
			Return(int64(0), entities.ErrInvalidCredentials)

		tokens, err := application.LoginUser(ctx, request)

		require.ErrorIs(t, err, entities.ErrInvalidCredentials)
		require.Zero(t, tokens)

		sessionService.AssertNumberOfCalls(t, "CreateSession", 0)
	})

	t.Run("create session error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := errors.New("create session error")

		userService.EXPECT().
			Authenticate(ctx, request.Login, request.Password).
			Return(userID, nil)

		sessionService.EXPECT().
			CreateSession(ctx, userID).
			Return(entities.TokenPair{}, expectedErr)

		tokens, err := application.LoginUser(ctx, request)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, tokens)
	})
}

func TestRefresh(t *testing.T) {
	t.Parallel()

	refreshToken := "old_refresh_token"

	expectedTokens := entities.TokenPair{
		AccessToken:  "new_access_token",
		RefreshToken: "new_refresh_token",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		sessionService.EXPECT().
			RefreshSession(ctx, refreshToken).
			Return(expectedTokens, nil)

		tokens, err := application.Refresh(ctx, refreshToken)

		require.NoError(t, err)
		require.Equal(t, expectedTokens, tokens)
	})

	t.Run("refresh session error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		sessionService.EXPECT().
			RefreshSession(ctx, refreshToken).
			Return(entities.TokenPair{}, entities.ErrInvalidRefreshToken)

		tokens, err := application.Refresh(ctx, refreshToken)

		require.ErrorIs(t, err, entities.ErrInvalidRefreshToken)
		require.Zero(t, tokens)
	})
}

func TestLogout(t *testing.T) {
	t.Parallel()

	sessionID := uuid.New()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		sessionService.EXPECT().
			Logout(ctx, sessionID).
			Return(nil)

		err := application.Logout(ctx, sessionID)

		require.NoError(t, err)
	})

	t.Run("logout error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		sessionService.EXPECT().
			Logout(ctx, sessionID).
			Return(entities.ErrInvalidAccessToken)

		err := application.Logout(ctx, sessionID)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
	})
}

func TestCreateVault(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	encryptedKey := []byte("encrypted_key")
	salt := make([]byte, 16)

	expectedVault := entities.Vault{
		ID:           uuid.New(),
		UserID:       userID,
		EncryptedKey: encryptedKey,
		Salt:         salt,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		vaultService.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(expectedVault, nil)

		vault, err := application.CreateVault(
			ctx,
			userID,
			encryptedKey,
			salt,
		)

		require.NoError(t, err)
		require.Equal(t, expectedVault, vault)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		vaultService.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(
				entities.Vault{},
				entities.ErrVaultAlreadyExists,
			)

		vault, err := application.CreateVault(
			ctx,
			userID,
			encryptedKey,
			salt,
		)

		require.ErrorIs(t, err, entities.ErrVaultAlreadyExists)
		require.Zero(t, vault)
	})
}

func TestGetVault(t *testing.T) {
	t.Parallel()

	userID := int64(1)

	expectedVault := entities.Vault{
		ID:           uuid.New(),
		UserID:       userID,
		EncryptedKey: []byte("encrypted-key"),
		Salt:         []byte("1234567890123456"),
		ArgonTime:    3,
		ArgonMemory:  64 * 1024,
		ArgonThreads: 4,
		ArgonKeyLen:  32,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(expectedVault, nil)

		vault, err := application.GetVault(ctx, userID)

		require.NoError(t, err)
		require.Equal(t, expectedVault, vault)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(entities.Vault{}, entities.ErrVaultNotFound)

		vault, err := application.GetVault(ctx, userID)

		require.ErrorIs(t, err, entities.ErrVaultNotFound)
		require.Zero(t, vault)
	})
}

func TestCreateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()

	encryptedData := []byte("encrypted-data")
	binaryData := []byte("encrypted-binary-data")
	nonce := make([]byte, 12)

	expectedVault := entities.Vault{
		ID:     uuid.New(),
		UserID: userID,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedData := entities.UserData{
			ID:            dataID,
			UserID:        userID,
			Type:          entities.UserDataTypeText,
			EncryptedData: encryptedData,
			Nonce:         nonce,
			Version:       1,
		}

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(expectedVault, nil)

		userDataService.EXPECT().
			CreateUserData(
				ctx,
				userID,
				entities.UserDataTypeText,
				encryptedData,
				nonce,
				[]byte(nil),
			).
			Return(expectedData, nil)

		result, err := application.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeText,
			encryptedData,
			nonce,
			nil,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
	})

	t.Run("binary success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		filePath := "test.bin"

		expectedData := entities.UserData{
			ID:            dataID,
			UserID:        userID,
			Type:          entities.UserDataTypeBinary,
			EncryptedData: encryptedData,
			Nonce:         nonce,
			FilePath:      &filePath,
			Version:       1,
		}

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(expectedVault, nil)

		userDataService.EXPECT().
			CreateUserData(
				ctx,
				userID,
				entities.UserDataTypeBinary,
				encryptedData,
				nonce,
				binaryData,
			).
			Return(expectedData, nil)

		result, err := application.CreateUserData(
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

	t.Run("vault not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(entities.Vault{}, entities.ErrVaultNotFound)

		result, err := application.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeText,
			encryptedData,
			nonce,
			nil,
		)

		require.ErrorIs(t, err, entities.ErrVaultNotFound)
		require.Zero(t, result)

		userDataService.AssertNumberOfCalls(t, "CreateUserData", 0)
	})

	t.Run("get vault error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := errors.New("database error")

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(entities.Vault{}, expectedErr)

		result, err := application.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeText,
			encryptedData,
			nonce,
			nil,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, result)

		userDataService.AssertNumberOfCalls(t, "CreateUserData", 0)
	})

	t.Run("create user data error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := entities.ErrInvalidBinaryData

		vaultService.EXPECT().
			GetVault(ctx, userID).
			Return(expectedVault, nil)

		userDataService.EXPECT().
			CreateUserData(
				ctx,
				userID,
				entities.UserDataTypeBinary,
				encryptedData,
				nonce,
				[]byte(nil),
			).
			Return(entities.UserData{}, expectedErr)

		result, err := application.CreateUserData(
			ctx,
			userID,
			entities.UserDataTypeBinary,
			encryptedData,
			nonce,
			nil,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, result)
	})
}

func TestGetUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()

	expectedData := entities.UserData{
		ID:            dataID,
		UserID:        userID,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: []byte("encrypted-data"),
		Nonce:         make([]byte, 12),
		Version:       1,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		userDataService.EXPECT().
			GetUserData(ctx, userID, dataID).
			Return(expectedData, nil)

		result, err := application.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := entities.ErrUserDataNotFound

		userDataService.EXPECT().
			GetUserData(ctx, userID, dataID).
			Return(entities.UserData{}, expectedErr)

		result, err := application.GetUserData(
			ctx,
			userID,
			dataID,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, result)
	})
}

func TestListUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)

	expectedData := []entities.UserData{
		{
			ID:            uuid.New(),
			UserID:        userID,
			Type:          entities.UserDataTypeCredentials,
			EncryptedData: []byte("encrypted-data"),
			Nonce:         make([]byte, 12),
			Version:       1,
		},
		{
			ID:            uuid.New(),
			UserID:        userID,
			Type:          entities.UserDataTypeBinary,
			EncryptedData: []byte("encrypted-metadata"),
			Nonce:         make([]byte, 12),
			Version:       1,
		},
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		p := pagination.NewPagination(1, 20)

		userDataService.EXPECT().
			ListUserData(ctx, userID, p).
			Return(expectedData, nil)

		result, err := application.ListUserData(
			ctx,
			userID,
			p,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		p := pagination.NewPagination(1, 20)

		expectedErr := errors.New("database error")

		userDataService.EXPECT().
			ListUserData(ctx, userID, p).
			Return(nil, expectedErr)

		result, err := application.ListUserData(
			ctx,
			userID,
			p,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, result)
	})
}

func TestUpdateUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	dataID := uuid.New()
	now := time.Now().UTC()

	req := entities.UpdateUserDataRequest{
		DataID:        dataID,
		Version:       1,
		EncryptedData: []byte("updated-encrypted-data"),
		Nonce:         make([]byte, 12),
	}

	expectedData := entities.UserData{
		ID:            dataID,
		UserID:        userID,
		Type:          entities.UserDataTypeCredentials,
		EncryptedData: req.EncryptedData,
		Nonce:         req.Nonce,
		Version:       2,
		CreatedAt:     now.Add(-time.Hour),
		UpdatedAt:     now,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		userDataService.EXPECT().
			UpdateUserData(ctx, userID, req).
			Return(expectedData, nil)

		result, err := application.UpdateUserData(
			ctx,
			userID,
			req,
		)

		require.NoError(t, err)
		require.Equal(t, expectedData, result)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := entities.ErrUserDataVersionConflict

		userDataService.EXPECT().
			UpdateUserData(ctx, userID, req).
			Return(entities.UserData{}, expectedErr)

		result, err := application.UpdateUserData(
			ctx,
			userID,
			req,
		)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, result)
	})
}

func TestDeleteUserData(t *testing.T) {
	t.Parallel()

	userID := int64(1)

	req := entities.DeleteUserDataRequest{
		DataID:  uuid.New(),
		Version: 1,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		userDataService.EXPECT().
			DeleteUserData(ctx, userID, req).
			Return(nil)

		err := application.DeleteUserData(ctx, userID, req)

		require.NoError(t, err)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		userService := mocks.NewUserService(t)
		sessionService := mocks.NewSessionService(t)
		vaultService := mocks.NewVaultService(t)
		userDataService := mocks.NewUserDataService(t)

		application := NewApp(
			userService,
			sessionService,
			vaultService,
			userDataService,
			zap.NewNop(),
		)

		expectedErr := entities.ErrUserDataVersionConflict

		userDataService.EXPECT().
			DeleteUserData(ctx, userID, req).
			Return(expectedErr)

		err := application.DeleteUserData(ctx, userID, req)

		require.ErrorIs(t, err, expectedErr)
	})
}
