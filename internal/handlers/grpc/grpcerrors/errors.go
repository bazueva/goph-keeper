// Package grpcerrors предоставляет методы преобразования
// общих доменных ошибок в gRPC-ошибки.
package grpcerrors

import (
	"errors"

	"github.com/bazueva/goph-keeper-proto/proto"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HydrateError преобразует общую доменную ошибку в gRPC-ошибку.
func HydrateError(err error) error {
	switch {
	case err == nil:
		return nil

	case errors.Is(err, entities.ErrInvalidAccessToken):
		return New(
			codes.Unauthenticated,
			entities.ErrInvalidAccessToken,
			proto.ErrorCode_ERROR_CODE_INVALID_ACCESS_TOKEN,
		)

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}

// New создаёт gRPC-ошибку с кодом доменной ошибки.
func New(
	code codes.Code,
	err error,
	errorCode proto.ErrorCode,
) error {
	if err == nil {
		return nil
	}

	st := status.New(code, err.Error())

	stWithDetails, detailsErr := st.WithDetails(&proto.ErrorDetails{
		Code: errorCode,
	})
	if detailsErr != nil {
		return st.Err()
	}

	return stWithDetails.Err()
}
