package grpchandlers

import (
	"errors"
	"fmt"
	"testing"

	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/proto"
)

func TestRegister(t *testing.T) {
	t.Parallel()

	const (
		login        = "test_user"
		password     = "secure_password"
		userID       = int64(1)
		accessToken  = "access_token"
		refreshToken = "refresh_token"
	)

	tests := []struct {
		name            string
		appResponse     entities.RegisterResponse
		appErr          error
		expectedCode    codes.Code
		expectedMessage string
	}{
		{
			name: "success",
			appResponse: entities.RegisterResponse{
				UserID:       userID,
				AccessToken:  accessToken,
				RefreshToken: refreshToken,
			},
			expectedCode: codes.OK,
		},
		{
			name:            "invalid login",
			appErr:          entities.ErrInvalidLogin,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: "invalid login",
		},
		{
			name:            "invalid password",
			appErr:          entities.ErrInvalidPassword,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: "invalid password",
		},
		{
			name: "user already exists",
			appErr: fmt.Errorf(
				"create user: %w",
				entities.ErrUserAlreadyExists,
			),
			expectedCode:    codes.AlreadyExists,
			expectedMessage: "user already exists",
		},
		{
			name:            "internal error",
			appErr:          errors.New("database connection failed"),
			expectedCode:    codes.Internal,
			expectedMessage: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			application := mocks.NewApplication(t)
			handler := NewAuthHandler(application)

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

			if tt.expectedCode != codes.OK {
				require.Error(t, err)
				require.Nil(t, response)
				require.Equal(t, tt.expectedCode, status.Code(err))
				require.Equal(t, tt.expectedMessage, status.Convert(err).Message())

				return
			}

			require.NoError(t, err)
			require.NotNil(t, response)
			require.Equal(t, tt.appResponse.UserID, response.GetUserId())
			require.Equal(t, tt.appResponse.AccessToken, response.GetAccessToken())
			require.Equal(t, tt.appResponse.RefreshToken, response.GetRefreshToken())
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
		expectedCode     codes.Code
		expectedMessage  string
	}{
		{
			name:   "success",
			tokens: tokens,
			expectedResponse: &proto.LoginResponse{
				AccessToken:  tokens.AccessToken,
				RefreshToken: tokens.RefreshToken,
			},
			expectedCode: codes.OK,
		},
		{
			name:            "invalid credentials",
			applicationErr:  entities.ErrInvalidCredentials,
			expectedCode:    codes.Unauthenticated,
			expectedMessage: "invalid credentials",
		},
		{
			name:            "internal error",
			applicationErr:  errors.New("database error"),
			expectedCode:    codes.Internal,
			expectedMessage: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			application := mocks.NewApplication(t)
			handler := NewAuthHandler(application)

			application.EXPECT().
				LoginUser(ctx, expectedRequest).
				Return(tt.tokens, tt.applicationErr)

			response, err := handler.Login(ctx, request)

			if tt.applicationErr != nil {
				require.Error(t, err)
				require.Nil(t, response)
				require.Equal(t, tt.expectedCode, status.Code(err))
				require.Equal(
					t,
					tt.expectedMessage,
					status.Convert(err).Message(),
				)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedResponse, response)
			}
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
		expectedCode     codes.Code
		expectedMessage  string
	}{
		{
			name:   "success",
			tokens: tokens,
			expectedResponse: &proto.RefreshResponse{
				AccessToken:  tokens.AccessToken,
				RefreshToken: tokens.RefreshToken,
			},
			expectedCode: codes.OK,
		},
		{
			name:            "invalid refresh token",
			applicationErr:  entities.ErrInvalidRefreshToken,
			expectedCode:    codes.Unauthenticated,
			expectedMessage: "invalid refresh token",
		},
		{
			name:            "internal error",
			applicationErr:  errors.New("database error"),
			expectedCode:    codes.Internal,
			expectedMessage: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			application := mocks.NewApplication(t)
			handler := NewAuthHandler(application)

			application.EXPECT().
				Refresh(ctx, request.RefreshToken).
				Return(tt.tokens, tt.applicationErr)

			response, err := handler.Refresh(ctx, request)

			if tt.applicationErr != nil {
				require.Error(t, err)
				require.Nil(t, response)
				require.Equal(t, tt.expectedCode, status.Code(err))
				require.Equal(
					t,
					tt.expectedMessage,
					status.Convert(err).Message(),
				)
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.expectedResponse, response)
			}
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
		handler := NewAuthHandler(application)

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
		handler := NewAuthHandler(application)

		response, err := handler.Logout(ctx, &proto.LogoutRequest{})

		require.Nil(t, response)
		require.Equal(t, codes.Unauthenticated, status.Code(err))

		application.AssertNumberOfCalls(t, "Logout", 0)
	})

	t.Run("logout error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID:    1,
			SessionID: sessionID,
		})

		application := mocks.NewApplication(t)
		handler := NewAuthHandler(application)

		application.EXPECT().
			Logout(ctx, sessionID).
			Return(entities.ErrInvalidAccessToken)

		response, err := handler.Logout(ctx, &proto.LogoutRequest{})

		require.Nil(t, response)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
		require.Equal(
			t,
			"invalid access token",
			status.Convert(err).Message(),
		)
	})
}
