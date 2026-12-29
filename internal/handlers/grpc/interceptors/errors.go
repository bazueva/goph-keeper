package interceptors

import (
	"context"
	"errors"
	"strings"

	"github.com/bazueva/goph-keeper-proto/proto"
	authhandler "github.com/bazueva/goph-keeper/internal/handlers/grpc/auth"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/grpcerrors"
	userdatahandler "github.com/bazueva/goph-keeper/internal/handlers/grpc/user_data"
	vaulthandler "github.com/bazueva/goph-keeper/internal/handlers/grpc/vault"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NewErrorInterceptor создаёт interceptor для централизованного
// преобразования и логирования ошибок gRPC-запросов.
func NewErrorInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		response, err := handler(ctx, req)
		if err == nil {
			return response, nil
		}

		grpcErr := hydrateError(info.FullMethod, err)

		grpcerrors.LogInternalError(
			logger,
			info.FullMethod,
			err,
			grpcErr,
		)

		return nil, grpcErr
	}
}

// hydrateError преобразует ошибку с учётом вызываемого gRPC-сервиса.
func hydrateError(method string, err error) error {
	if err == nil {
		return nil
	}

	if grpcStatus, ok := status.FromError(err); ok {
		if grpcStatus.Code() == codes.Internal {
			return status.Error(codes.Internal, "internal server error")
		}

		return grpcStatus.Err()
	}

	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, context.Canceled.Error())

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(
			codes.DeadlineExceeded,
			context.DeadlineExceeded.Error(),
		)
	}

	switch {
	case strings.HasPrefix(
		method,
		"/"+proto.AuthService_ServiceDesc.ServiceName+"/",
	):
		return authhandler.HydrateError(err)

	case strings.HasPrefix(
		method,
		"/"+proto.VaultService_ServiceDesc.ServiceName+"/",
	):
		return vaulthandler.HydrateError(err)

	case strings.HasPrefix(
		method,
		"/"+proto.UserDataService_ServiceDesc.ServiceName+"/",
	):
		return userdatahandler.HydrateError(err)

	default:
		return grpcerrors.HydrateError(err)
	}
}
