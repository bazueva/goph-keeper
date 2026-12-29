package auth

import (
	"errors"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HydrateError преобразует ошибки регистрации
// и аутентификации пользователей в gRPC-ошибки.
func HydrateError(err error) error {
	switch {
	case errors.Is(err, entities.ErrInvalidLogin):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidLogin.Error(),
		)

	case errors.Is(err, entities.ErrInvalidPassword):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidPassword.Error(),
		)

	case errors.Is(err, entities.ErrUserAlreadyExists):
		return status.Error(
			codes.AlreadyExists,
			entities.ErrUserAlreadyExists.Error(),
		)

	case errors.Is(err, entities.ErrInvalidCredentials):
		return status.Error(
			codes.Unauthenticated,
			entities.ErrInvalidCredentials.Error(),
		)

	case errors.Is(err, entities.ErrInvalidRefreshToken):
		return status.Error(
			codes.Unauthenticated,
			entities.ErrInvalidRefreshToken.Error(),
		)

	default:
		return grpcerrors.HydrateError(err)
	}
}
