package app

import (
	"errors"
	"testing"

	"github.com/bazueva/goph-keeper/internal/app/mocks"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
			zap.NewNop(),
		)

		userService.EXPECT().
			Authenticate(ctx, request.Login, request.Password).
			Return(0, entities.ErrInvalidCredentials)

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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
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

		application := NewApp(
			userService,
			sessionService,
			zap.NewNop(),
		)

		sessionService.EXPECT().
			Logout(ctx, sessionID).
			Return(entities.ErrInvalidAccessToken)

		err := application.Logout(ctx, sessionID)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
	})
}
