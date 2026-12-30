package auth

import (
	"errors"
	"fmt"
	"testing"

	"github.com/bazueva/goph-keeper-proto/proto"
	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/auth/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRegister(t *testing.T) {
	t.Parallel()

	login := "test_user"
	password := "secure_password"
	userID := int64(1)
	accessToken := "access_token"
	refreshToken := "refresh_token"

	tests := []struct {
		name        string
		appResponse entities.RegisterResponse
		appErr      error
	}{
		{
			name: "success",
			appResponse: entities.RegisterResponse{
				UserID:       userID,
				AccessToken:  accessToken,
				RefreshToken: refreshToken,
			},
		},
		{
			name:   "invalid login",
			appErr: entities.ErrInvalidLogin,
		},
		{
			name:   "invalid password",
			appErr: entities.ErrInvalidPassword,
		},
		{
			name: "user already exists",
			appErr: fmt.Errorf(
				"create user: %w",
				entities.ErrUserAlreadyExists,
			),
		},
		{
			name:   "internal error",
			appErr: errors.New("database connection failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			application := mocks.NewApplication(t)
			handler := NewHandler(application)

			req := &proto.RegisterRequest{
				Login:    login,
				Password: password,
			}

			application.EXPECT().
				RegisterUser(ctx, entities.RegisterRequest{
					Login:    login,
					Password: password,
				}).
				Return(tt.appResponse, tt.appErr)

			response, err := handler.Register(ctx, req)

			if tt.appErr != nil {
				require.ErrorIs(t, err, tt.appErr)
				require.Nil(t, response)

				return
			}

			require.NoError(t, err)
			require.Equal(t, &proto.RegisterResponse{
				UserId:       tt.appResponse.UserID,
				AccessToken:  tt.appResponse.AccessToken,
				RefreshToken: tt.appResponse.RefreshToken,
			}, response)
		})
	}
}

func TestLogin(t *testing.T) {
	t.Parallel()

	request := &proto.LoginRequest{
		Login:    "test_user",
		Password: "secure_password",
	}

	expectedRequest := entities.LoginRequest{
		Login:    request.Login,
		Password: request.Password,
	}

	tokens := entities.TokenPair{
		AccessToken:  "access_token",
		RefreshToken: "refresh_token",
	}

	tests := []struct {
		name             string
		tokens           entities.TokenPair
		applicationErr   error
		expectedResponse *proto.LoginResponse
	}{
		{
			name:   "success",
			tokens: tokens,
			expectedResponse: &proto.LoginResponse{
				AccessToken:  tokens.AccessToken,
				RefreshToken: tokens.RefreshToken,
			},
		},
		{
			name:           "invalid credentials",
			applicationErr: entities.ErrInvalidCredentials,
		},
		{
			name:           "internal error",
			applicationErr: errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			application := mocks.NewApplication(t)
			handler := NewHandler(application)

			application.EXPECT().
				LoginUser(ctx, expectedRequest).
				Return(tt.tokens, tt.applicationErr)

			response, err := handler.Login(ctx, request)

			if tt.applicationErr != nil {
				require.ErrorIs(t, err, tt.applicationErr)
				require.Nil(t, response)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expectedResponse, response)
		})
	}
}

func TestRefresh(t *testing.T) {
	t.Parallel()

	request := &proto.RefreshRequest{
		RefreshToken: "old_refresh_token",
	}

	tokens := entities.TokenPair{
		AccessToken:  "new_access_token",
		RefreshToken: "new_refresh_token",
	}

	tests := []struct {
		name             string
		tokens           entities.TokenPair
		applicationErr   error
		expectedResponse *proto.RefreshResponse
	}{
		{
			name:   "success",
			tokens: tokens,
			expectedResponse: &proto.RefreshResponse{
				AccessToken:  tokens.AccessToken,
				RefreshToken: tokens.RefreshToken,
			},
		},
		{
			name:           "invalid refresh token",
			applicationErr: entities.ErrInvalidRefreshToken,
		},
		{
			name:           "internal error",
			applicationErr: errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			application := mocks.NewApplication(t)
			handler := NewHandler(application)

			application.EXPECT().
				Refresh(ctx, request.RefreshToken).
				Return(tt.tokens, tt.applicationErr)

			response, err := handler.Refresh(ctx, request)

			if tt.applicationErr != nil {
				require.ErrorIs(t, err, tt.applicationErr)
				require.Nil(t, response)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expectedResponse, response)
		})
	}
}

func TestLogout(t *testing.T) {
	t.Parallel()

	sessionID := uuid.New()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID:    1,
			SessionID: sessionID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			Logout(ctx, sessionID).
			Return(nil)

		response, err := handler.Logout(ctx, &proto.LogoutRequest{})

		require.NoError(t, err)
		require.Equal(t, &proto.LogoutResponse{}, response)
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.Logout(ctx, &proto.LogoutRequest{})

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "Logout", 0)
	})

	t.Run("logout error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID:    1,
			SessionID: sessionID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			Logout(ctx, sessionID).
			Return(entities.ErrInvalidAccessToken)

		response, err := handler.Logout(ctx, &proto.LogoutRequest{})

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)
	})
}
