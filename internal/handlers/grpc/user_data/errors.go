package userdata

import (
	"errors"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HydrateError преобразует ошибки управления данными в gRPC-ошибки.
func HydrateError(err error) error {
	switch {
	case errors.Is(err, entities.ErrInvalidUserDataType):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidUserDataType.Error(),
		)

	case errors.Is(err, entities.ErrInvalidEncryptedData):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidEncryptedData.Error(),
		)

	case errors.Is(err, entities.ErrInvalidNonce):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidNonce.Error(),
		)

	case errors.Is(err, entities.ErrUserDataTooLarge):
		return status.Error(
			codes.ResourceExhausted,
			entities.ErrUserDataTooLarge.Error(),
		)

	case errors.Is(err, entities.ErrVaultNotFound):
		return status.Error(
			codes.FailedPrecondition,
			entities.ErrVaultNotFound.Error(),
		)

	case errors.Is(err, entities.ErrInvalidUserDataID):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidUserDataID.Error(),
		)

	case errors.Is(err, entities.ErrUserDataNotFound):
		return status.Error(
			codes.NotFound,
			entities.ErrUserDataNotFound.Error(),
		)

	case errors.Is(err, entities.ErrInvalidBinaryData):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidBinaryData.Error(),
		)

	case errors.Is(err, entities.ErrInvalidUserDataVersion):
		return status.Error(
			codes.InvalidArgument,
			entities.ErrInvalidUserDataVersion.Error(),
		)

	case errors.Is(err, entities.ErrUserDataVersionConflict):
		return status.Error(
			codes.Aborted,
			entities.ErrUserDataVersionConflict.Error(),
		)

	default:
		return grpcerrors.HydrateError(err)
	}
}
