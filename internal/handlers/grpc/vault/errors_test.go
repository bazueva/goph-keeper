package vault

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

	tests := []struct {
		name              string
		err               error
		expectedCode      codes.Code
		expectedErrorCode proto.ErrorCode
		expectedMessage   string
	}{
		{
			name:         "nil error",
			expectedCode: codes.OK,
		},
		{
			name:              "vault already exists",
			err:               entities.ErrVaultAlreadyExists,
			expectedCode:      codes.AlreadyExists,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_VAULT_ALREADY_EXISTS,
			expectedMessage:   entities.ErrVaultAlreadyExists.Error(),
		},
		{
			name:              "vault not found",
			err:               entities.ErrVaultNotFound,
			expectedCode:      codes.NotFound,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_VAULT_NOT_FOUND,
			expectedMessage:   entities.ErrVaultNotFound.Error(),
		},
		{
			name:              "invalid encrypted key",
			err:               entities.ErrInvalidEncryptedKey,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_ENCRYPTED_KEY,
			expectedMessage:   entities.ErrInvalidEncryptedKey.Error(),
		},
		{
			name:              "invalid vault salt",
			err:               entities.ErrInvalidVaultSalt,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_VAULT_SALT,
			expectedMessage:   entities.ErrInvalidVaultSalt.Error(),
		},
		{
			name:              "invalid access token",
			err:               entities.ErrInvalidAccessToken,
			expectedCode:      codes.Unauthenticated,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_ACCESS_TOKEN,
			expectedMessage:   entities.ErrInvalidAccessToken.Error(),
		},
		{
			name: "wrapped domain error",
			err: fmt.Errorf(
				"create vault: %w",
				entities.ErrVaultAlreadyExists,
			),
			expectedCode:      codes.AlreadyExists,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_VAULT_ALREADY_EXISTS,
			expectedMessage:   entities.ErrVaultAlreadyExists.Error(),
		},
		{
			name:            "internal error",
			err:             errors.New("database connection failed"),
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

			st, ok := status.FromError(err)

			require.True(t, ok)
			require.Equal(t, tt.expectedCode, st.Code())
			require.Equal(t, tt.expectedMessage, st.Message())

			details := st.Details()

			if tt.expectedCode == codes.Internal {
				require.Empty(t, details)

				return
			}

			require.Len(t, details, 1)

			errorDetails, ok := details[0].(*proto.ErrorDetails)

			require.True(t, ok)
			require.Equal(t, tt.expectedErrorCode, errorDetails.GetCode())
		})
	}
}
