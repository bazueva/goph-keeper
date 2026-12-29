package grpcerrors

import (
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LogInternalError записывает исходную ошибку,
// если она преобразована во внутреннюю ошибку gRPC.
func LogInternalError(
	logger *zap.Logger,
	method string,
	err error,
	grpcErr error,
) {
	if err == nil || status.Code(grpcErr) != codes.Internal {
		return
	}

	logger.Error(
		"Internal gRPC error",
		zap.String("method", method),
		zap.Error(err),
	)
}
