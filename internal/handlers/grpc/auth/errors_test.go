package auth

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
			name:              "invalid login",
			err:               entities.ErrInvalidLogin,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_LOGIN,
			expectedMessage:   "invalid login",
		},
		{
			name:              "invalid password",
			err:               entities.ErrInvalidPassword,
			expectedCode:      codes.InvalidArgument,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_PASSWORD,
			expectedMessage:   "invalid password",
		},
		{
			name:              "user already exists",
			err:               entities.ErrUserAlreadyExists,
			expectedCode:      codes.AlreadyExists,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_USER_ALREADY_EXISTS,
			expectedMessage:   "user already exists",
		},
		{
			name:              "invalid credentials",
			err:               entities.ErrInvalidCredentials,
			expectedCode:      codes.Unauthenticated,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_CREDENTIALS,
			expectedMessage:   "invalid credentials",
		},
		{
			name:              "invalid refresh token",
			err:               entities.ErrInvalidRefreshToken,
			expectedCode:      codes.Unauthenticated,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_REFRESH_TOKEN,
			expectedMessage:   "invalid refresh token",
		},
		{
			name:              "invalid access token",
			err:               entities.ErrInvalidAccessToken,
			expectedCode:      codes.Unauthenticated,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_INVALID_ACCESS_TOKEN,
			expectedMessage:   "invalid access token",
		},
		{
			name: "wrapped domain error",
			err: fmt.Errorf(
				"create user: %w",
				entities.ErrUserAlreadyExists,
			),
			expectedCode:      codes.AlreadyExists,
			expectedErrorCode: proto.ErrorCode_ERROR_CODE_USER_ALREADY_EXISTS,
			expectedMessage:   "user already exists",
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
