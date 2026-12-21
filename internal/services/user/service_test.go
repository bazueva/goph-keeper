package user

import (
	"errors"
	"strings"
	"testing"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/services/user/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func TestCreateUser(t *testing.T) {
	t.Parallel()

	login := "test_user"
	password := "secure_password"
	expectedID := int64(1)

	repositoryErr := errors.New("database error")

	tests := []struct {
		name          string
		login         string
		password      string
		expectedLogin string
		repositoryErr error
		expectedErr   error
	}{
		{
			name:          "success",
			login:         "Test_User",
			password:      password,
			expectedLogin: login,
		},
		{
			name:        "login too short",
			login:       "ab",
			password:    password,
			expectedErr: entities.ErrInvalidLogin,
		},
		{
			name:        "login too long",
			login:       strings.Repeat("a", 65),
			password:    password,
			expectedErr: entities.ErrInvalidLogin,
		},
		{
			name:        "invalid login characters",
			login:       "test@user",
			password:    password,
			expectedErr: entities.ErrInvalidLogin,
		},
		{
			name:        "password too short",
			login:       login,
			password:    strings.Repeat("я", 11),
			expectedErr: entities.ErrInvalidPassword,
		},
		{
			name:        "password too long",
			login:       login,
			password:    strings.Repeat("я", 37),
			expectedErr: entities.ErrInvalidPassword,
		},
		{
			name:          "maximum password byte length",
			login:         login,
			password:      strings.Repeat("я", 36),
			expectedLogin: login,
		},
		{
			name:          "user already exists",
			login:         login,
			password:      password,
			expectedLogin: login,
			repositoryErr: entities.ErrUserAlreadyExists,
			expectedErr:   entities.ErrUserAlreadyExists,
		},
		{
			name:          "repository error",
			login:         login,
			password:      password,
			expectedLogin: login,
			repositoryErr: repositoryErr,
			expectedErr:   repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			repository := mocks.NewUserRepository(t)
			service := NewService(repository, zap.NewNop())

			if tt.expectedLogin != "" {
				var returnedID int64

				if tt.repositoryErr == nil {
					returnedID = expectedID
				}

				repository.EXPECT().
					CreateUser(
						ctx,
						tt.expectedLogin,
						mock.MatchedBy(func(hash string) bool {
							return bcrypt.CompareHashAndPassword(
								[]byte(hash),
								[]byte(tt.password),
							) == nil
						}),
					).
					Return(returnedID, tt.repositoryErr)
			}

			userID, err := service.CreateUser(
				ctx,
				tt.login,
				tt.password,
			)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.Zero(t, userID)
			} else {
				require.NoError(t, err)
				require.Equal(t, expectedID, userID)
			}

			if tt.expectedLogin == "" {
				repository.AssertNumberOfCalls(t, "CreateUser", 0)
			}
		})
	}
}

func TestAuthenticate(t *testing.T) {
	t.Parallel()

	login := "test_user"
	password := "secure_password"
	expectedID := int64(1)

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.MinCost,
	)
	require.NoError(t, err)

	user := entities.User{
		ID:           expectedID,
		Login:        login,
		PasswordHash: string(passwordHash),
	}

	repositoryErr := errors.New("database error")

	tests := []struct {
		name               string
		login              string
		password           string
		expectedLogin      string
		user               entities.User
		repositoryErr      error
		updateLastLogin    bool
		updateLastLoginErr error
		expectedErr        error
	}{
		{
			name:            "success",
			login:           "Test_User",
			password:        password,
			expectedLogin:   login,
			user:            user,
			updateLastLogin: true,
		},
		{
			name:        "invalid login",
			login:       "test@user",
			password:    password,
			expectedErr: entities.ErrInvalidCredentials,
		},
		{
			name:        "empty password",
			login:       login,
			password:    "",
			expectedErr: entities.ErrInvalidCredentials,
		},
		{
			name:        "password too long",
			login:       login,
			password:    strings.Repeat("я", 37),
			expectedErr: entities.ErrInvalidCredentials,
		},
		{
			name:          "user not found",
			login:         login,
			password:      password,
			expectedLogin: login,
			repositoryErr: entities.ErrUserNotFound,
			expectedErr:   entities.ErrInvalidCredentials,
		},
		{
			name:          "invalid password",
			login:         login,
			password:      "wrong_password",
			expectedLogin: login,
			user:          user,
			expectedErr:   entities.ErrInvalidCredentials,
		},
		{
			name:          "repository error",
			login:         login,
			password:      password,
			expectedLogin: login,
			repositoryErr: repositoryErr,
			expectedErr:   repositoryErr,
		},
		{
			name:          "invalid password hash",
			login:         login,
			password:      password,
			expectedLogin: login,
			user: entities.User{
				ID:           expectedID,
				Login:        login,
				PasswordHash: "invalid_hash",
			},
			expectedErr: bcrypt.ErrHashTooShort,
		},
		{
			name:               "update last login error",
			login:              login,
			password:           password,
			expectedLogin:      login,
			user:               user,
			updateLastLogin:    true,
			updateLastLoginErr: repositoryErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			repository := mocks.NewUserRepository(t)
			service := NewService(repository, zap.NewNop())

			if tt.expectedLogin != "" {
				repository.EXPECT().
					GetUserByLogin(ctx, tt.expectedLogin).
					Return(tt.user, tt.repositoryErr)
			}

			if tt.updateLastLogin {
				repository.EXPECT().
					UpdateLastLoginAt(ctx, tt.user.ID).
					Return(tt.updateLastLoginErr)
			}

			userID, err := service.Authenticate(
				ctx,
				tt.login,
				tt.password,
			)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.Zero(t, userID)
			} else {
				require.NoError(t, err)
				require.Equal(t, expectedID, userID)
			}

			if tt.expectedLogin == "" {
				repository.AssertNumberOfCalls(t, "GetUserByLogin", 0)
			}

			if !tt.updateLastLogin {
				repository.AssertNumberOfCalls(t, "UpdateLastLoginAt", 0)
			}
		})
	}
}
