// Package grpcerrors предоставляет методы преобразования
// общих доменных ошибок в gRPC-ошибки.
package grpcerrors

import (
	"errors"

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
		return status.Error(
			codes.Unauthenticated,
			entities.ErrInvalidAccessToken.Error(),
		)

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
