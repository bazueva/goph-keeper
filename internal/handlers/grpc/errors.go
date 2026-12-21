package grpchandlers

import (
	"errors"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// hydrateError преобразует доменную ошибку в gRPC-ошибку.
func hydrateError(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, entities.ErrInvalidLogin):
		return status.Error(codes.InvalidArgument, entities.ErrInvalidLogin.Error())

	case errors.Is(err, entities.ErrInvalidPassword):
		return status.Error(codes.InvalidArgument, entities.ErrInvalidPassword.Error())

	case errors.Is(err, entities.ErrUserAlreadyExists):
		return status.Error(codes.AlreadyExists, entities.ErrUserAlreadyExists.Error())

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

	case errors.Is(err, entities.ErrInvalidAccessToken):
		return status.Error(
			codes.Unauthenticated,
			entities.ErrInvalidAccessToken.Error(),
		)

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
