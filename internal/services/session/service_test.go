package session

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/infrastructure/token"
	"github.com/bazueva/goph-keeper/internal/services/session/mocks"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateSession(t *testing.T) {
	t.Parallel()

	userID := int64(123)
	accessToken := "access_token"
	refreshToken := "refresh_token"
	refreshTokenHash := make([]byte, 32)
	expiresAt := time.Now().UTC().Add(30 * 24 * time.Hour)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		var sessionID uuid.UUID

		tokenService.EXPECT().
			GenerateAccessToken(
				userID,
				mock.MatchedBy(func(id uuid.UUID) bool {
					return id != uuid.Nil
				}),
			).
			Run(func(_ int64, id uuid.UUID) {
				sessionID = id
			}).
			Return(accessToken, nil)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return(refreshToken, nil)

		tokenService.EXPECT().
			HashRefreshToken(refreshToken).
			Return(refreshTokenHash)

		tokenService.EXPECT().
			RefreshTokenExpiresAt().
			Return(expiresAt)

		repository.EXPECT().
			CreateSession(
				ctx,
				mock.MatchedBy(func(session entities.Session) bool {
					return session.ID == sessionID &&
						sessionID != uuid.Nil &&
						session.UserID == userID &&
						session.ExpiresAt.Equal(expiresAt) &&
						string(session.RefreshTokenHash) == string(refreshTokenHash)
				}),
			).
			Return(nil)

		result, err := service.CreateSession(ctx, userID)

		require.NoError(t, err)
		require.Equal(t, entities.TokenPair{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		}, result)
	})

	t.Run("access token error", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		expectedErr := errors.New("access token error")

		tokenService.EXPECT().
			GenerateAccessToken(userID, mock.Anything).
			Return("", expectedErr)

		result, err := service.CreateSession(t.Context(), userID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "generate access token: access token error")
		require.Zero(t, result)
	})

	t.Run("refresh token error", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		expectedErr := errors.New("refresh token error")

		tokenService.EXPECT().
			GenerateAccessToken(userID, mock.Anything).
			Return(accessToken, nil)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return("", expectedErr)

		result, err := service.CreateSession(t.Context(), userID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "generate refresh token: refresh token error")
		require.Zero(t, result)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		expectedErr := errors.New("database error")

		tokenService.EXPECT().
			GenerateAccessToken(userID, mock.Anything).
			Return(accessToken, nil)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return(refreshToken, nil)

		tokenService.EXPECT().
			HashRefreshToken(refreshToken).
			Return(refreshTokenHash)

		tokenService.EXPECT().
			RefreshTokenExpiresAt().
			Return(expiresAt)

		repository.EXPECT().
			CreateSession(ctx, mock.Anything).
			Return(expectedErr)

		result, err := service.CreateSession(ctx, userID)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create session: database error")
		require.Zero(t, result)
	})
}

func TestRefreshSession(t *testing.T) {
	t.Parallel()

	oldRefreshToken := "old_refresh_token"
	newRefreshToken := "new_refresh_token"
	accessToken := "access_token"

	oldTokenHash := []byte("old_token_hash")
	newTokenHash := []byte("new_token_hash")

	expiresAt := time.Now().Add(30 * 24 * time.Hour)

	session := entities.Session{
		ID:     uuid.New(),
		UserID: 1,
	}

	expectedTokens := entities.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}

	expectedErr := errors.New("unexpected error")

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			HashRefreshToken(oldRefreshToken).
			Return(oldTokenHash)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return(newRefreshToken, nil)

		tokenService.EXPECT().
			HashRefreshToken(newRefreshToken).
			Return(newTokenHash)

		tokenService.EXPECT().
			RefreshTokenExpiresAt().
			Return(expiresAt)

		repository.EXPECT().
			RefreshSession(ctx, oldTokenHash, newTokenHash, expiresAt).
			Return(session, nil)

		tokenService.EXPECT().
			GenerateAccessToken(session.UserID, session.ID).
			Return(accessToken, nil)

		tokens, err := service.RefreshSession(ctx, oldRefreshToken)

		require.NoError(t, err)
		require.Equal(t, expectedTokens, tokens)
	})

	t.Run("empty refresh token", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokens, err := service.RefreshSession(t.Context(), "")

		require.ErrorIs(t, err, entities.ErrInvalidRefreshToken)
		require.Zero(t, tokens)
	})

	t.Run("generate refresh token error", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			HashRefreshToken(oldRefreshToken).
			Return(oldTokenHash)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return("", expectedErr)

		tokens, err := service.RefreshSession(
			t.Context(),
			oldRefreshToken,
		)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "generate refresh token")
		require.Zero(t, tokens)
	})

	t.Run("session not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			HashRefreshToken(oldRefreshToken).
			Return(oldTokenHash)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return(newRefreshToken, nil)

		tokenService.EXPECT().
			HashRefreshToken(newRefreshToken).
			Return(newTokenHash)

		tokenService.EXPECT().
			RefreshTokenExpiresAt().
			Return(expiresAt)

		repository.EXPECT().
			RefreshSession(ctx, oldTokenHash, newTokenHash, expiresAt).
			Return(entities.Session{}, entities.ErrSessionNotFound)

		tokens, err := service.RefreshSession(ctx, oldRefreshToken)

		require.ErrorIs(t, err, entities.ErrInvalidRefreshToken)
		require.Zero(t, tokens)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			HashRefreshToken(oldRefreshToken).
			Return(oldTokenHash)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return(newRefreshToken, nil)

		tokenService.EXPECT().
			HashRefreshToken(newRefreshToken).
			Return(newTokenHash)

		tokenService.EXPECT().
			RefreshTokenExpiresAt().
			Return(expiresAt)

		repository.EXPECT().
			RefreshSession(ctx, oldTokenHash, newTokenHash, expiresAt).
			Return(entities.Session{}, expectedErr)

		tokens, err := service.RefreshSession(ctx, oldRefreshToken)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "refresh session")
		require.Zero(t, tokens)
	})

	t.Run("generate access token error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			HashRefreshToken(oldRefreshToken).
			Return(oldTokenHash)

		tokenService.EXPECT().
			GenerateRefreshToken().
			Return(newRefreshToken, nil)

		tokenService.EXPECT().
			HashRefreshToken(newRefreshToken).
			Return(newTokenHash)

		tokenService.EXPECT().
			RefreshTokenExpiresAt().
			Return(expiresAt)

		repository.EXPECT().
			RefreshSession(ctx, oldTokenHash, newTokenHash, expiresAt).
			Return(session, nil)

		tokenService.EXPECT().
			GenerateAccessToken(session.UserID, session.ID).
			Return("", expectedErr)

		tokens, err := service.RefreshSession(ctx, oldRefreshToken)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "generate access token")
		require.Zero(t, tokens)
	})
}

func TestValidateSession(t *testing.T) {
	t.Parallel()

	accessToken := "access_token"
	sessionID := uuid.New()
	userID := int64(1)

	claims := &token.Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "1",
		},
	}

	expectedSession := entities.Session{
		ID:        sessionID,
		UserID:    userID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}

	expectedErr := errors.New("unexpected error")

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			ValidateAccessToken(accessToken).
			Return(claims, nil)

		repository.EXPECT().
			GetActiveSession(ctx, sessionID).
			Return(expectedSession, nil)

		session, err := service.ValidateSession(ctx, accessToken)

		require.NoError(t, err)
		require.Equal(t, expectedSession, session)
	})

	t.Run("invalid access token", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			ValidateAccessToken(accessToken).
			Return(nil, expectedErr)

		session, err := service.ValidateSession(t.Context(), accessToken)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Zero(t, session)
	})

	t.Run("invalid user ID", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		invalidClaims := &token.Claims{
			SessionID: sessionID,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject: "invalid",
			},
		}

		tokenService.EXPECT().
			ValidateAccessToken(accessToken).
			Return(invalidClaims, nil)

		session, err := service.ValidateSession(t.Context(), accessToken)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Zero(t, session)
	})

	t.Run("session not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			ValidateAccessToken(accessToken).
			Return(claims, nil)

		repository.EXPECT().
			GetActiveSession(ctx, sessionID).
			Return(entities.Session{}, entities.ErrSessionNotFound)

		session, err := service.ValidateSession(ctx, accessToken)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Zero(t, session)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		tokenService.EXPECT().
			ValidateAccessToken(accessToken).
			Return(claims, nil)

		repository.EXPECT().
			GetActiveSession(ctx, sessionID).
			Return(entities.Session{}, expectedErr)

		session, err := service.ValidateSession(ctx, accessToken)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "get active session")
		require.Zero(t, session)
	})

	t.Run("session owner mismatch", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		otherSession := expectedSession
		otherSession.UserID = 2

		tokenService.EXPECT().
			ValidateAccessToken(accessToken).
			Return(claims, nil)

		repository.EXPECT().
			GetActiveSession(ctx, sessionID).
			Return(otherSession, nil)

		session, err := service.ValidateSession(ctx, accessToken)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Zero(t, session)
	})
}

func TestLogout(t *testing.T) {
	t.Parallel()

	sessionID := uuid.New()
	expectedErr := errors.New("unexpected error")

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		repository.EXPECT().
			DeleteSession(ctx, sessionID).
			Return(nil)

		err := service.Logout(ctx, sessionID)

		require.NoError(t, err)
	})

	t.Run("session not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		repository.EXPECT().
			DeleteSession(ctx, sessionID).
			Return(entities.ErrSessionNotFound)

		err := service.Logout(ctx, sessionID)

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
	})

	t.Run("delete session error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewSessionRepository(t)
		tokenService := mocks.NewTokenService(t)

		service := NewService(repository, tokenService)

		repository.EXPECT().
			DeleteSession(ctx, sessionID).
			Return(expectedErr)

		err := service.Logout(ctx, sessionID)

		require.ErrorIs(t, err, expectedErr)
		require.ErrorContains(t, err, "delete session")
	})
}
