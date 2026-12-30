package interceptors

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/bazueva/goph-keeper-proto/proto"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestErrorInterceptor(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		core, logs := observer.New(zap.ErrorLevel)
		logger := zap.New(core)

		interceptor := NewErrorInterceptor(logger)

		request := &proto.GetUserDataRequest{}
		expectedResponse := &proto.GetUserDataResponse{
			UserDataId: "test-id",
		}

		ctx := t.Context()

		handler := func(
			handlerCtx context.Context,
			req any,
		) (any, error) {
			require.Equal(t, ctx, handlerCtx)
			require.Equal(t, request, req)

			return expectedResponse, nil
		}

		response, err := interceptor(
			ctx,
			request,
			&grpc.UnaryServerInfo{
				FullMethod: proto.UserDataService_GetUserData_FullMethodName,
			},
			handler,
		)

		require.NoError(t, err)
		require.Equal(t, expectedResponse, response)
		require.Zero(t, logs.Len())
	})

	t.Run("domain errors", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name            string
			method          string
			handlerErr      error
			expectedCode    codes.Code
			expectedMessage string
		}{
			{
				name:            "auth error",
				method:          proto.AuthService_Login_FullMethodName,
				handlerErr:      entities.ErrInvalidCredentials,
				expectedCode:    codes.Unauthenticated,
				expectedMessage: entities.ErrInvalidCredentials.Error(),
			},
			{
				name:            "vault not found",
				method:          proto.VaultService_GetVault_FullMethodName,
				handlerErr:      entities.ErrVaultNotFound,
				expectedCode:    codes.NotFound,
				expectedMessage: entities.ErrVaultNotFound.Error(),
			},
			{
				name:            "vault required for user data",
				method:          proto.UserDataService_CreateUserData_FullMethodName,
				handlerErr:      entities.ErrVaultNotFound,
				expectedCode:    codes.FailedPrecondition,
				expectedMessage: entities.ErrVaultNotFound.Error(),
			},
			{
				name:            "user data not found",
				method:          proto.UserDataService_GetUserData_FullMethodName,
				handlerErr:      entities.ErrUserDataNotFound,
				expectedCode:    codes.NotFound,
				expectedMessage: entities.ErrUserDataNotFound.Error(),
			},
			{
				name:   "wrapped domain error",
				method: proto.AuthService_Register_FullMethodName,
				handlerErr: fmt.Errorf(
					"create user: %w",
					entities.ErrUserAlreadyExists,
				),
				expectedCode:    codes.AlreadyExists,
				expectedMessage: entities.ErrUserAlreadyExists.Error(),
			},
			{
				name:            "unknown service",
				method:          "/gophkeeper.UnknownService/Get",
				handlerErr:      entities.ErrInvalidAccessToken,
				expectedCode:    codes.Unauthenticated,
				expectedMessage: entities.ErrInvalidAccessToken.Error(),
			},
			{
				name:   "existing grpc status",
				method: proto.AuthService_Logout_FullMethodName,
				handlerErr: status.Error(
					codes.Unauthenticated,
					"invalid access token",
				),
				expectedCode:    codes.Unauthenticated,
				expectedMessage: "invalid access token",
			},
			{
				name:            "context canceled",
				method:          proto.UserDataService_GetUserData_FullMethodName,
				handlerErr:      context.Canceled,
				expectedCode:    codes.Canceled,
				expectedMessage: context.Canceled.Error(),
			},
			{
				name:            "deadline exceeded",
				method:          proto.UserDataService_GetUserData_FullMethodName,
				handlerErr:      context.DeadlineExceeded,
				expectedCode:    codes.DeadlineExceeded,
				expectedMessage: context.DeadlineExceeded.Error(),
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				core, logs := observer.New(zap.ErrorLevel)
				logger := zap.New(core)

				interceptor := NewErrorInterceptor(logger)

				handler := func(
					_ context.Context,
					_ any,
				) (any, error) {
					return nil, tt.handlerErr
				}

				response, err := interceptor(
					t.Context(),
					nil,
					&grpc.UnaryServerInfo{
						FullMethod: tt.method,
					},
					handler,
				)

				require.Nil(t, response)
				require.Error(t, err)
				require.Equal(t, tt.expectedCode, status.Code(err))
				require.Equal(
					t,
					tt.expectedMessage,
					status.Convert(err).Message(),
				)

				require.Zero(t, logs.Len())
			})
		}
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		core, logs := observer.New(zap.ErrorLevel)
		logger := zap.New(core)

		interceptor := NewErrorInterceptor(logger)

		method := proto.UserDataService_GetUserData_FullMethodName
		expectedErr := errors.New("database connection failed")

		handler := func(
			_ context.Context,
			_ any,
		) (any, error) {
			return nil, expectedErr
		}

		response, err := interceptor(
			t.Context(),
			nil,
			&grpc.UnaryServerInfo{
				FullMethod: method,
			},
			handler,
		)

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Equal(
			t,
			"internal server error",
			status.Convert(err).Message(),
		)

		require.Equal(t, 1, logs.Len())

		entry := logs.All()[0]

		require.Equal(t, zap.ErrorLevel, entry.Level)
		require.Equal(t, "Internal gRPC error", entry.Message)

		fields := entry.ContextMap()

		require.Equal(t, method, fields["method"])
		require.Equal(t, expectedErr.Error(), fields["error"])
	})

	t.Run("existing internal grpc status", func(t *testing.T) {
		t.Parallel()

		core, logs := observer.New(zap.ErrorLevel)
		logger := zap.New(core)

		interceptor := NewErrorInterceptor(logger)

		method := proto.UserDataService_GetUserData_FullMethodName

		expectedErr := status.Error(
			codes.Internal,
			"file storage error",
		)

		handler := func(
			_ context.Context,
			_ any,
		) (any, error) {
			return nil, expectedErr
		}

		response, err := interceptor(
			t.Context(),
			nil,
			&grpc.UnaryServerInfo{
				FullMethod: method,
			},
			handler,
		)

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Equal(
			t,
			"internal server error",
			status.Convert(err).Message(),
		)

		require.Equal(t, 1, logs.Len())

		fields := logs.All()[0].ContextMap()

		require.Equal(t, method, fields["method"])
		require.Equal(t, expectedErr.Error(), fields["error"])
	})
}
