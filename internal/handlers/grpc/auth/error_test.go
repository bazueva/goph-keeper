package auth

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
			name:            "invalid login",
			err:             entities.ErrInvalidLogin,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidLogin.Error(),
		},
		{
			name:            "invalid password",
			err:             entities.ErrInvalidPassword,
			expectedCode:    codes.InvalidArgument,
			expectedMessage: entities.ErrInvalidPassword.Error(),
		},
		{
			name:            "user already exists",
			err:             entities.ErrUserAlreadyExists,
			expectedCode:    codes.AlreadyExists,
			expectedMessage: entities.ErrUserAlreadyExists.Error(),
		},
		{
			name:            "invalid credentials",
			err:             entities.ErrInvalidCredentials,
			expectedCode:    codes.Unauthenticated,
			expectedMessage: entities.ErrInvalidCredentials.Error(),
		},
		{
			name:            "invalid refresh token",
			err:             entities.ErrInvalidRefreshToken,
			expectedCode:    codes.Unauthenticated,
			expectedMessage: entities.ErrInvalidRefreshToken.Error(),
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
				"create user: %w",
				entities.ErrUserAlreadyExists,
			),
			expectedCode:    codes.AlreadyExists,
			expectedMessage: entities.ErrUserAlreadyExists.Error(),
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
