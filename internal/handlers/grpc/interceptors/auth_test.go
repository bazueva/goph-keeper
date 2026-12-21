package interceptors

import (
	"context"
	"errors"
	"testing"

	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/interceptors/mocks"
	"github.com/bazueva/goph-keeper/proto"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthInterceptor(t *testing.T) {
	t.Parallel()

	accessToken := "access_token"
	request := &proto.LogoutRequest{}
	expectedResponse := &proto.LogoutResponse{}

	session := entities.Session{
		ID:     uuid.New(),
		UserID: 1,
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: proto.AuthService_Logout_FullMethodName,
	}

	t.Run("public methods", func(t *testing.T) {
		t.Parallel()

		methods := []string{
			proto.AuthService_Register_FullMethodName,
			proto.AuthService_Login_FullMethodName,
			proto.AuthService_Refresh_FullMethodName,
		}

		for _, method := range methods {
			t.Run(method, func(t *testing.T) {
				t.Parallel()

				ctx := t.Context()

				sessionService := mocks.NewSessionService(t)
				interceptor := NewAuthInterceptor(sessionService)

				handlerCalled := false

				handler := func(
					handlerCtx context.Context,
					req any,
				) (any, error) {
					handlerCalled = true

					require.Equal(t, ctx, handlerCtx)
					require.Equal(t, request, req)

					return expectedResponse, nil
				}

				response, err := interceptor(
					ctx,
					request,
					&grpc.UnaryServerInfo{FullMethod: method},
					handler,
				)

				require.NoError(t, err)
				require.Equal(t, expectedResponse, response)
				require.True(t, handlerCalled)
			})
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := metadata.NewIncomingContext(
			t.Context(),
			metadata.Pairs("authorization", "Bearer "+accessToken),
		)

		sessionService := mocks.NewSessionService(t)
		interceptor := NewAuthInterceptor(sessionService)

		sessionService.EXPECT().
			ValidateSession(ctx, accessToken).
			Return(session, nil)

		handlerCalled := false

		handler := func(
			handlerCtx context.Context,
			req any,
		) (any, error) {
			handlerCalled = true

			data, ok := authcontext.FromContext(handlerCtx)

			require.True(t, ok)
			require.Equal(t, session.UserID, data.UserID)
			require.Equal(t, session.ID, data.SessionID)
			require.Equal(t, request, req)

			return expectedResponse, nil
		}

		response, err := interceptor(ctx, request, info, handler)

		require.NoError(t, err)
		require.Equal(t, expectedResponse, response)
		require.True(t, handlerCalled)
	})

	t.Run("missing metadata", func(t *testing.T) {
		t.Parallel()

		sessionService := mocks.NewSessionService(t)
		interceptor := NewAuthInterceptor(sessionService)

		handler := func(context.Context, any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		}

		response, err := interceptor(
			t.Context(),
			request,
			info,
			handler,
		)

		require.Nil(t, response)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("invalid authorization header", func(t *testing.T) {
		t.Parallel()

		ctx := metadata.NewIncomingContext(
			t.Context(),
			metadata.Pairs("authorization", "Basic "+accessToken),
		)

		sessionService := mocks.NewSessionService(t)
		interceptor := NewAuthInterceptor(sessionService)

		handler := func(context.Context, any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		}

		response, err := interceptor(ctx, request, info, handler)

		require.Nil(t, response)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("invalid access token", func(t *testing.T) {
		t.Parallel()

		ctx := metadata.NewIncomingContext(
			t.Context(),
			metadata.Pairs("authorization", "Bearer "+accessToken),
		)

		sessionService := mocks.NewSessionService(t)
		interceptor := NewAuthInterceptor(sessionService)

		sessionService.EXPECT().
			ValidateSession(ctx, accessToken).
			Return(entities.Session{}, entities.ErrInvalidAccessToken)

		handler := func(context.Context, any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		}

		response, err := interceptor(ctx, request, info, handler)

		require.Nil(t, response)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
		require.Equal(t, "invalid access token", status.Convert(err).Message())
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		ctx := metadata.NewIncomingContext(
			t.Context(),
			metadata.Pairs("authorization", "Bearer "+accessToken),
		)

		sessionService := mocks.NewSessionService(t)
		interceptor := NewAuthInterceptor(sessionService)

		sessionService.EXPECT().
			ValidateSession(ctx, accessToken).
			Return(entities.Session{}, errors.New("database error"))

		handler := func(context.Context, any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		}

		response, err := interceptor(ctx, request, info, handler)

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Equal(t, "internal server error", status.Convert(err).Message())
	})
}
