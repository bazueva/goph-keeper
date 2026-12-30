package auth

import (
	"errors"

	"github.com/bazueva/goph-keeper-proto/proto"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	"google.golang.org/grpc/codes"
)

// HydrateError преобразует ошибки регистрации
// и аутентификации пользователей в gRPC-ошибки.
func HydrateError(err error) error {
	switch {
	case errors.Is(err, entities.ErrInvalidLogin):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidLogin,
			proto.ErrorCode_ERROR_CODE_INVALID_LOGIN,
		)

	case errors.Is(err, entities.ErrInvalidPassword):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidPassword,
			proto.ErrorCode_ERROR_CODE_INVALID_PASSWORD,
		)

	case errors.Is(err, entities.ErrUserAlreadyExists):
		return grpcerrors.New(
			codes.AlreadyExists,
			entities.ErrUserAlreadyExists,
			proto.ErrorCode_ERROR_CODE_USER_ALREADY_EXISTS,
		)

	case errors.Is(err, entities.ErrInvalidCredentials):
		return grpcerrors.New(
			codes.Unauthenticated,
			entities.ErrInvalidCredentials,
			proto.ErrorCode_ERROR_CODE_INVALID_CREDENTIALS,
		)

	case errors.Is(err, entities.ErrInvalidRefreshToken):
		return grpcerrors.New(
			codes.Unauthenticated,
			entities.ErrInvalidRefreshToken,
			proto.ErrorCode_ERROR_CODE_INVALID_REFRESH_TOKEN,
		)

	default:
		return grpcerrors.HydrateError(err)
	}
}
