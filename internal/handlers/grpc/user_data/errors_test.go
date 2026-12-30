package userdata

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
			name:              "invalid user data type",
			err:               entities.ErrInvalidUserDataType,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_USER_DATA_TYPE,
			expectedMessage:   entities.ErrInvalidUserDataType.Error(),
		},
		{
			name:              "invalid encrypted data",
			err:               entities.ErrInvalidEncryptedData,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_ENCRYPTED_DATA,
			expectedMessage:   entities.ErrInvalidEncryptedData.Error(),
		},
		{
			name:              "invalid nonce",
			err:               entities.ErrInvalidNonce,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_NONCE,
			expectedMessage:   entities.ErrInvalidNonce.Error(),
		},
		{
			name:              "invalid binary data",
			err:               entities.ErrInvalidBinaryData,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_BINARY_DATA,
			expectedMessage:   entities.ErrInvalidBinaryData.Error(),
		},
		{
			name:              "user data too large",
			err:               entities.ErrUserDataTooLarge,
			expectedCode:      codes.ResourceExhausted,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_USER_DATA_TOO_LARGE,
			expectedMessage:   entities.ErrUserDataTooLarge.Error(),
		},
		{
			name:              "user data not found",
			err:               entities.ErrUserDataNotFound,
			expectedCode:      codes.NotFound,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_USER_DATA_NOT_FOUND,
			expectedMessage:   entities.ErrUserDataNotFound.Error(),
		},
		{
			name:              "user data version conflict",
			err:               entities.ErrUserDataVersionConflict,
			expectedCode:      codes.Aborted,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_USER_DATA_VERSION_CONFLICT,
			expectedMessage:   entities.ErrUserDataVersionConflict.Error(),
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
				"update user data: %w",
				entities.ErrUserDataVersionConflict,
			),
			expectedCode:      codes.Aborted,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_USER_DATA_VERSION_CONFLICT,
			expectedMessage:   entities.ErrUserDataVersionConflict.Error(),
		},
		{
			name:            "internal error",
			err:             errors.New("database connection failed"),
			expectedCode:    codes.Internal,
			expectedMessage: "internal server error",
		},
		{
			name:              "vault not found",
			err:               entities.ErrVaultNotFound,
			expectedCode:      codes.FailedPrecondition,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_VAULT_NOT_FOUND,
			expectedMessage:   entities.ErrVaultNotFound.Error(),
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
