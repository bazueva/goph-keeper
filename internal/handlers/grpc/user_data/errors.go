package userdata

import (
	"errors"

	"github.com/bazueva/goph-keeper-proto/proto"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	"google.golang.org/grpc/codes"
)

// HydrateError преобразует ошибки управления данными в gRPC-ошибки.
func HydrateError(err error) error {
	switch {
	case errors.Is(err, entities.ErrInvalidUserDataType):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidUserDataType,
			proto.ErrorCode_ERROR_CODE_INVALID_USER_DATA_TYPE,
		)

	case errors.Is(err, entities.ErrInvalidEncryptedData):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidEncryptedData,
			proto.ErrorCode_ERROR_CODE_INVALID_ENCRYPTED_DATA,
		)

	case errors.Is(err, entities.ErrInvalidNonce):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidNonce,
			proto.ErrorCode_ERROR_CODE_INVALID_NONCE,
		)

	case errors.Is(err, entities.ErrInvalidBinaryData):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidBinaryData,
			proto.ErrorCode_ERROR_CODE_INVALID_BINARY_DATA,
		)

	case errors.Is(err, entities.ErrUserDataTooLarge):
		return grpcerrors.New(
			codes.ResourceExhausted,
			entities.ErrUserDataTooLarge,
			proto.ErrorCode_ERROR_CODE_USER_DATA_TOO_LARGE,
		)

	case errors.Is(err, entities.ErrUserDataNotFound):
		return grpcerrors.New(
			codes.NotFound,
			entities.ErrUserDataNotFound,
			proto.ErrorCode_ERROR_CODE_USER_DATA_NOT_FOUND,
		)

	case errors.Is(err, entities.ErrUserDataVersionConflict):
		return grpcerrors.New(
			codes.Aborted,
			entities.ErrUserDataVersionConflict,
			proto.ErrorCode_ERROR_CODE_USER_DATA_VERSION_CONFLICT,
		)

	case errors.Is(err, entities.ErrVaultNotFound):
		return grpcerrors.New(
			codes.FailedPrecondition,
			entities.ErrVaultNotFound,
			proto.ErrorCode_ERROR_CODE_VAULT_NOT_FOUND,
		)

	default:
		return grpcerrors.HydrateError(err)
	}
}
