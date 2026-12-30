package vault

import (
	"errors"

	"github.com/bazueva/goph-keeper-proto/proto"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	"google.golang.org/grpc/codes"
)

// HydrateError преобразует ошибки управления
// хранилищами в gRPC-ошибки.
func HydrateError(err error) error {
	switch {
	case errors.Is(err, entities.ErrVaultAlreadyExists):
		return grpcerrors.New(
			codes.AlreadyExists,
			entities.ErrVaultAlreadyExists,
			proto.ErrorCode_ERROR_CODE_VAULT_ALREADY_EXISTS,
		)

	case errors.Is(err, entities.ErrVaultNotFound):
		return grpcerrors.New(
			codes.NotFound,
			entities.ErrVaultNotFound,
			proto.ErrorCode_ERROR_CODE_VAULT_NOT_FOUND,
		)

	case errors.Is(err, entities.ErrInvalidEncryptedKey):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidEncryptedKey,
			proto.ErrorCode_ERROR_CODE_INVALID_ENCRYPTED_KEY,
		)

	case errors.Is(err, entities.ErrInvalidVaultSalt):
		return grpcerrors.New(
			codes.InvalidArgument,
			entities.ErrInvalidVaultSalt,
			proto.ErrorCode_ERROR_CODE_INVALID_VAULT_SALT,
		)

	default:
		return grpcerrors.HydrateError(err)
	}
}
