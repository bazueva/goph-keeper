package interceptors

import (
	"context"
	"errors"
	"strings"

	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// SessionService описывает методы проверки сессии пользователя.
type SessionService interface {
	ValidateSession(ctx context.Context, accessToken string) (entities.Session, error)
}

// NewAuthInterceptor создаёт interceptor для проверки аутентификации.
func NewAuthInterceptor(sessionService SessionService) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if isPublicMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		accessToken, err := extractAccessToken(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		session, err := sessionService.ValidateSession(ctx, accessToken)
		if errors.Is(err, entities.ErrInvalidAccessToken) {
			return nil, status.Error(
				codes.Unauthenticated,
				entities.ErrInvalidAccessToken.Error(),
			)
		}
		if err != nil {
			return nil, status.Error(codes.Internal, "internal server error")
		}

		ctx = authcontext.WithAuthData(ctx, authcontext.AuthData{
			UserID:    session.UserID,
			SessionID: session.ID,
		})

		return handler(ctx, req)
	}
}

func isPublicMethod(method string) bool {
	switch method {
	case proto.AuthService_Register_FullMethodName,
		proto.AuthService_Login_FullMethodName,
		proto.AuthService_Refresh_FullMethodName:
		return true
	default:
		return false
	}
}

func extractAccessToken(ctx context.Context) (string, error) {
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 {
		return "", entities.ErrInvalidAccessToken
	}

	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", entities.ErrInvalidAccessToken
	}

	return parts[1], nil
}
