package grpcerrors

import (
	"errors"
	"fmt"
	"testing"

	"github.com/bazueva/goph-keeper-proto/proto"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestHydrateError(t *testing.T) {
	t.Parallel()

	t.Run("nil error", func(t *testing.T) {
		t.Parallel()

		err := HydrateError(nil)

		require.NoError(t, err)
	})

	t.Run("invalid access token", func(t *testing.T) {
		t.Parallel()

		err := HydrateError(entities.ErrInvalidAccessToken)

		require.Error(t, err)

		st := status.Convert(err)

		require.Equal(t, codes.Unauthenticated, st.Code())
		require.Equal(t, entities.ErrInvalidAccessToken.Error(), st.Message())

		details := st.Details()

		require.Len(t, details, 1)

		errorDetails, ok := details[0].(*proto.ErrorDetails)

		require.True(t, ok)
		require.Equal(
			t,
			proto.ErrorCode_ERROR_CODE_INVALID_ACCESS_TOKEN,
			errorDetails.GetCode(),
		)
	})

	t.Run("wrapped invalid access token", func(t *testing.T) {
		t.Parallel()

		expectedErr := fmt.Errorf(
			"validate session: %w",
			entities.ErrInvalidAccessToken,
		)

		err := HydrateError(expectedErr)

		require.Error(t, err)

		st := status.Convert(err)

		require.Equal(t, codes.Unauthenticated, st.Code())
		require.Equal(t, entities.ErrInvalidAccessToken.Error(), st.Message())

		details := st.Details()

		require.Len(t, details, 1)

		errorDetails, ok := details[0].(*proto.ErrorDetails)

		require.True(t, ok)
		require.Equal(
			t,
			proto.ErrorCode_ERROR_CODE_INVALID_ACCESS_TOKEN,
			errorDetails.GetCode(),
		)
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		err := HydrateError(errors.New("database connection failed"))

		require.Error(t, err)

		st := status.Convert(err)

		require.Equal(t, codes.Internal, st.Code())
		require.Equal(t, "internal server error", st.Message())
		require.Empty(t, st.Details())
	})
}
