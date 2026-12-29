package grpcerrors

import (
	"errors"
	"fmt"
	"testing"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestHydrateError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		err             error
		expectedCode    codes.Code
		expectedMessage string
	}{
		{
			name:         "nil error",
			expectedCode: codes.OK,
		},
		{
			name:            "invalid access token",
			err:             entities.ErrInvalidAccessToken,
			expectedCode:    codes.Unauthenticated,
			expectedMessage: "invalid access token",
		},
		{
			name: "wrapped error",
			err: fmt.Errorf(
				"validate access token: %w",
				entities.ErrInvalidAccessToken,
			),
			expectedCode:    codes.Unauthenticated,
			expectedMessage: "invalid access token",
		},
		{
			name:            "internal error",
			err:             errors.New("database error"),
			expectedCode:    codes.Internal,
			expectedMessage: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := HydrateError(tt.err)

			if tt.err == nil {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)
			require.Equal(t, tt.expectedCode, status.Code(err))
			require.Equal(t, tt.expectedMessage, status.Convert(err).Message())
		})
	}
}
