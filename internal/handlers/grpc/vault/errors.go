package vault

import (
	"errors"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HydrateError преобразует ошибки управления
// хранилищами в gRPC-ошибки.
func HydrateError(err error) error {
	switch {
	case errors.Is(err, entities.ErrVaultAlreadyExists):
		return status.Error(
			codes.AlreadyExists,
			entities.ErrVaultAlreadyExists.Error(),
		)

	case errors.Is(err, entities.ErrInvalidEncryptedKey):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidEncryptedKey.Error(),
		)

	case errors.Is(err, entities.ErrInvalidVaultSalt):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidVaultSalt.Error(),
		)

	case errors.Is(err, entities.ErrVaultNotFound):
		return status.Error(
			codes.NotFound,
			entities.ErrVaultNotFound.Error(),
		)

	default:
		return grpcerrors.HydrateError(err)
	}
}
