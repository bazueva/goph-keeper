package app

import (
	"context"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// UserService описывает методы управления пользователями.
type UserService interface {
	CreateUser(ctx context.Context, login, password string) (int64, error)
	Authenticate(ctx context.Context, login, password string) (int64, error)
}

// SessionService описывает методы управления сессиями пользователей.
type SessionService interface {
	CreateSession(ctx context.Context, userID int64) (entities.TokenPair, error)
	RefreshSession(ctx context.Context, refreshToken string) (entities.TokenPair, error)
	Logout(ctx context.Context, sessionID uuid.UUID) error
}

type app struct {
	userService    UserService
	sessionService SessionService

	logger *zap.Logger
}

// Refresh обновляет сессию пользователя и возвращает новую пару токенов.
func (a *app) Refresh(
	ctx context.Context,
	refreshToken string,
) (entities.TokenPair, error) {
	return a.sessionService.RefreshSession(ctx, refreshToken)
}

// Logout завершает текущую сессию пользователя.
func (a *app) Logout(ctx context.Context, sessionID uuid.UUID) error {
	return a.sessionService.Logout(ctx, sessionID)
}

// RegisterUser регистрирует нового пользователя
// и создаёт для него сессию.
func (a *app) RegisterUser(
	ctx context.Context,
	req entities.RegisterRequest,
) (entities.RegisterResponse, error) {
	userID, err := a.userService.CreateUser(
		ctx,
		req.Login,
		req.Password,
	)
	if err != nil {
		return entities.RegisterResponse{}, err
	}

	tokens, err := a.sessionService.CreateSession(ctx, userID)
	if err != nil {
		a.logger.Error(
			"Failed to create session after registration",
			zap.Int64("user_id", userID),
			zap.Error(err),
		)

		return entities.RegisterResponse{
			UserID: userID,
		}, nil
	}

	return entities.RegisterResponse{
		UserID:       userID,
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

// LoginUser аутентифицирует пользователя и создаёт для него сессию.
func (a *app) LoginUser(
	ctx context.Context,
	req entities.LoginRequest,
) (entities.TokenPair, error) {
	userID, err := a.userService.Authenticate(
		ctx,
		req.Login,
		req.Password,
	)
	if err != nil {
		return entities.TokenPair{}, err
	}

	return a.sessionService.CreateSession(ctx, userID)
}

// NewApp создаёт экземпляр приложения.
func NewApp(
	userService UserService,
	sessionService SessionService,
	logger *zap.Logger,
) *app {
	return &app{
		userService:    userService,
		sessionService: sessionService,
		logger:         logger,
	}
}
