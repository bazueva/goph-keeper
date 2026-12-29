package vault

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
			name:            "vault already exists",
			err:             entities.ErrVaultAlreadyExists,
			expectedCode:    codes.AlreadyExists,
			expectedMessage: entities.ErrVaultAlreadyExists.Error(),
		},
		{
			name:            "invalid encrypted key",
			err:             entities.ErrInvalidEncryptedKey,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidEncryptedKey.Error(),
		},
		{
			name:            "invalid vault salt",
			err:             entities.ErrInvalidVaultSalt,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidVaultSalt.Error(),
		},
		{
			name:            "vault not found",
			err:             entities.ErrVaultNotFound,
			expectedCode:    codes.NotFound,
			expectedMessage: entities.ErrVaultNotFound.Error(),
		},
		{
			name:            "invalid access token",
			err:             entities.ErrInvalidAccessToken,
			expectedCode:    codes.Unauthenticated,
			expectedMessage: entities.ErrInvalidAccessToken.Error(),
		},
		{
			name: "wrapped domain error",
			err: fmt.Errorf(
				"create vault: %w",
				entities.ErrVaultAlreadyExists,
			),
			expectedCode:    codes.AlreadyExists,
			expectedMessage: entities.ErrVaultAlreadyExists.Error(),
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

			if tt.expectedCode == codes.OK {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			require.Equal(t, tt.expectedCode, status.Code(err))
			require.Equal(
				t,
				tt.expectedMessage,
				status.Convert(err).Message(),
			)
		})
	}
}
