package grpcerrors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLogInternalError(t *testing.T) {
	t.Parallel()

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		core, logs := observer.New(zap.ErrorLevel)
		logger := zap.New(core)

		err := errors.New("database error")

		grpcErr := status.Error(
			codes.Internal,
			"internal server error",
		)

		LogInternalError(
			logger,
			"GetUserData",
			err,
			grpcErr,
		)

		require.Equal(t, 1, logs.Len())

		entry := logs.All()[0]

		require.Equal(t, zap.ErrorLevel, entry.Level)
		require.Equal(t, "Internal gRPC error", entry.Message)

		fields := entry.ContextMap()

		require.Equal(t, "GetUserData", fields["method"])
		require.Equal(t, "database error", fields["error"])
	})

	t.Run("domain errors", func(t *testing.T) {
		t.Parallel()

		testCodes := []codes.Code{
			codes.InvalidArgument,
			codes.NotFound,
			codes.AlreadyExists,
			codes.Unauthenticated,
			codes.FailedPrecondition,
			codes.ResourceExhausted,
		}

		for _, code := range testCodes {
			t.Run(code.String(), func(t *testing.T) {
				t.Parallel()

				core, logs := observer.New(zap.ErrorLevel)
				logger := zap.New(core)

				err := errors.New("domain error")
				grpcErr := status.Error(code, err.Error())

				LogInternalError(
					logger,
					"GetUserData",
					err,
					grpcErr,
				)

				require.Zero(t, logs.Len())
			})
		}
	})

	t.Run("nil error", func(t *testing.T) {
		t.Parallel()

		core, logs := observer.New(zap.ErrorLevel)
		logger := zap.New(core)

		LogInternalError(
			logger,
			"GetUserData",
			nil,
			nil,
		)

		require.Zero(t, logs.Len())
	})
}
