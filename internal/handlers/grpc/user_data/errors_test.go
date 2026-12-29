package userdata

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
			name:            "invalid user data type",
			err:             entities.ErrInvalidUserDataType,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidUserDataType.Error(),
		},
		{
			name:            "invalid encrypted data",
			err:             entities.ErrInvalidEncryptedData,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidEncryptedData.Error(),
		},
		{
			name:            "invalid nonce",
			err:             entities.ErrInvalidNonce,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidNonce.Error(),
		},
		{
			name:            "user data too large",
			err:             entities.ErrUserDataTooLarge,
			expectedCode:    codes.ResourceExhausted,
			expectedMessage: entities.ErrUserDataTooLarge.Error(),
		},
		{
			name:            "vault not found",
			err:             entities.ErrVaultNotFound,
			expectedCode:    codes.FailedPrecondition,
			expectedMessage: entities.ErrVaultNotFound.Error(),
		},
		{
			name:            "invalid user data id",
			err:             entities.ErrInvalidUserDataID,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidUserDataID.Error(),
		},
		{
			name:            "user data not found",
			err:             entities.ErrUserDataNotFound,
			expectedCode:    codes.NotFound,
			expectedMessage: entities.ErrUserDataNotFound.Error(),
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
				"get user data: %w",
				entities.ErrUserDataNotFound,
			),
			expectedCode:    codes.NotFound,
			expectedMessage: entities.ErrUserDataNotFound.Error(),
		},
		{
			name:            "internal error",
			err:             errors.New("file storage error"),
			expectedCode:    codes.Internal,
			expectedMessage: "internal server error",
		},
		{
			name:            "invalid binary data",
			err:             entities.ErrInvalidBinaryData,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidBinaryData.Error(),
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
