package app

import (
	"context"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/pagination"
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

// VaultService описывает методы управления хранилищами.
type VaultService interface {
	CreateVault(
		ctx context.Context,
		userID int64,
		encryptedKey []byte,
		salt []byte,
	) (entities.Vault, error)

	GetVault(
		ctx context.Context,
		userID int64,
	) (entities.Vault, error)
}

// UserDataService описывает методы управления данными пользователя.
type UserDataService interface {
	CreateUserData(
		ctx context.Context,
		userID int64,
		dataType entities.UserDataType,
		encryptedData []byte,
		nonce []byte,
		binaryData []byte,
	) (entities.UserData, error)

	GetUserData(
		ctx context.Context,
		userID int64,
		dataID uuid.UUID,
	) (entities.UserData, error)

	ListUserData(
		ctx context.Context,
		userID int64,
		p *pagination.Pagination,
	) ([]entities.UserData, error)

	UpdateUserData(
		ctx context.Context,
		userID int64,
		req entities.UpdateUserDataRequest,
	) (entities.UserData, error)

	DeleteUserData(
		ctx context.Context,
		userID int64,
		req entities.DeleteUserDataRequest,
	) error
}

type app struct {
	userService     UserService
	sessionService  SessionService
	vaultService    VaultService
	userDataService UserDataService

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

// CreateVault создаёт хранилище пользователя.
func (a *app) CreateVault(
	ctx context.Context,
	userID int64,
	encryptedKey []byte,
	salt []byte,
) (entities.Vault, error) {
	return a.vaultService.CreateVault(
		ctx,
		userID,
		encryptedKey,
		salt,
	)
}

// GetVault возвращает хранилище пользователя.
func (a *app) GetVault(
	ctx context.Context,
	userID int64,
) (entities.Vault, error) {
	return a.vaultService.GetVault(ctx, userID)
}

// CreateUserData создаёт запись в хранилище пользователя.
func (a *app) CreateUserData(
	ctx context.Context,
	userID int64,
	dataType entities.UserDataType,
	encryptedData []byte,
	nonce []byte,
	binaryData []byte,
) (entities.UserData, error) {
	if _, err := a.vaultService.GetVault(ctx, userID); err != nil {
		return entities.UserData{}, err
	}

	return a.userDataService.CreateUserData(
		ctx,
		userID,
		dataType,
		encryptedData,
		nonce,
		binaryData,
	)
}

// GetUserData возвращает данные пользователя по идентификатору.
func (a *app) GetUserData(
	ctx context.Context,
	userID int64,
	dataID uuid.UUID,
) (entities.UserData, error) {
	return a.userDataService.GetUserData(ctx, userID, dataID)
}

// ListUserData возвращает список записей пользователя.
func (a *app) ListUserData(
	ctx context.Context,
	userID int64,
	p *pagination.Pagination,
) ([]entities.UserData, error) {
	return a.userDataService.ListUserData(ctx, userID, p)
}

// UpdateUserData обновляет данные пользователя.
func (a *app) UpdateUserData(
	ctx context.Context,
	userID int64,
	req entities.UpdateUserDataRequest,
) (entities.UserData, error) {
	return a.userDataService.UpdateUserData(ctx, userID, req)
}

// DeleteUserData удаляет данные пользователя.
func (a *app) DeleteUserData(
	ctx context.Context,
	userID int64,
	req entities.DeleteUserDataRequest,
) error {
	return a.userDataService.DeleteUserData(ctx, userID, req)
}

// NewApp создаёт экземпляр приложения.
func NewApp(
	userService UserService,
	sessionService SessionService,
	vaultService VaultService,
	userDataService UserDataService,
	logger *zap.Logger,
) *app {
	return &app{
		userService:     userService,
		sessionService:  sessionService,
		vaultService:    vaultService,
		userDataService: userDataService,
		logger:          logger,
	}
}
