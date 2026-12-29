// Package auth предоставляет gRPC-обработчики
// регистрации и аутентификации пользователей.
package auth

import (
	"context"

	"github.com/bazueva/goph-keeper-proto/proto"
	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/google/uuid"
)

// Application описывает методы приложения
// для управления аутентификацией пользователей.
type Application interface {
	RegisterUser(
		ctx context.Context,
		req entities.RegisterRequest,
	) (entities.RegisterResponse, error)

	LoginUser(
		ctx context.Context,
		req entities.LoginRequest,
	) (entities.TokenPair, error)

	Refresh(
		ctx context.Context,
		refreshToken string,
	) (entities.TokenPair, error)

	Logout(ctx context.Context, sessionID uuid.UUID) error
}

type handler struct {
	proto.UnimplementedAuthServiceServer
	application Application
}

// NewHandler создаёт обработчик аутентификации пользователей.
func NewHandler(app Application) *handler {
	return &handler{
		application: app,
	}
}

// Register регистрирует нового пользователя.
func (h *handler) Register(
	ctx context.Context,
	req *proto.RegisterRequest,
) (*proto.RegisterResponse, error) {
	response, err := h.application.RegisterUser(
		ctx,
		entities.RegisterRequest{
			Login:    req.GetLogin(),
			Password: req.GetPassword(),
		},
	)
	if err != nil {
		return nil, err
	}

	return &proto.RegisterResponse{
		UserId:       response.UserID,
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
	}, nil
}

// Login выполняет вход пользователя.
func (h *handler) Login(
	ctx context.Context,
	req *proto.LoginRequest,
) (*proto.LoginResponse, error) {
	tokens, err := h.application.LoginUser(
		ctx,
		entities.LoginRequest{
			Login:    req.GetLogin(),
			Password: req.GetPassword(),
		},
	)
	if err != nil {
		return nil, err
	}

	return &proto.LoginResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

// Refresh обновляет пару токенов пользователя.
func (h *handler) Refresh(
	ctx context.Context,
	req *proto.RefreshRequest,
) (*proto.RefreshResponse, error) {
	tokens, err := h.application.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, err
	}

	return &proto.RefreshResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

// Logout завершает текущую сессию пользователя.
func (h *handler) Logout(
	ctx context.Context,
	_ *proto.LogoutRequest,
) (*proto.LogoutResponse, error) {
	data, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	if err := h.application.Logout(ctx, data.SessionID); err != nil {
		return nil, err
	}

	return &proto.LogoutResponse{}, nil
}
