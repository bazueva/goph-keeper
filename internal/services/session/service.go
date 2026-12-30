package session

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/infrastructure/token"
	"github.com/google/uuid"
)

// SessionRepository описывает методы управления сессиями пользователей.
type SessionRepository interface {
	CreateSession(ctx context.Context, session entities.Session) error
	RefreshSession(
		ctx context.Context,
		oldTokenHash []byte,
		newTokenHash []byte,
		expiresAt time.Time,
	) (entities.Session, error)
	GetActiveSession(ctx context.Context, sessionID uuid.UUID) (entities.Session, error)
	DeleteSession(ctx context.Context, sessionID uuid.UUID) error
}

// TokenService описывает методы генерации токенов.
type TokenService interface {
	GenerateAccessToken(userID int64, sessionID uuid.UUID) (string, error)
	GenerateRefreshToken() (string, error)
	HashRefreshToken(refreshToken string) []byte
	RefreshTokenExpiresAt() time.Time
	ValidateAccessToken(accessToken string) (*token.Claims, error)
}

type service struct {
	sessionRepository SessionRepository
	tokenService      TokenService
}

// NewService создаёт сервис управления сессиями пользователей.
func NewService(
	sessionRepository SessionRepository,
	tokenService TokenService,
) *service {
	return &service{
		sessionRepository: sessionRepository,
		tokenService:      tokenService,
	}
}

// RefreshSession обновляет сессию пользователя.
func (s *service) RefreshSession(
	ctx context.Context,
	refreshToken string,
) (entities.TokenPair, error) {
	if refreshToken == "" {
		return entities.TokenPair{}, entities.ErrInvalidRefreshToken
	}

	oldTokenHash := s.tokenService.HashRefreshToken(refreshToken)

	newRefreshToken, err := s.tokenService.GenerateRefreshToken()
	if err != nil {
		return entities.TokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}

	newTokenHash := s.tokenService.HashRefreshToken(newRefreshToken)

	session, err := s.sessionRepository.RefreshSession(
		ctx,
		oldTokenHash,
		newTokenHash,
		s.tokenService.RefreshTokenExpiresAt(),
	)
	if errors.Is(err, entities.ErrSessionNotFound) {
		return entities.TokenPair{}, entities.ErrInvalidRefreshToken
	}
	if err != nil {
		return entities.TokenPair{}, fmt.Errorf("refresh session: %w", err)
	}

	accessToken, err := s.tokenService.GenerateAccessToken(
		session.UserID,
		session.ID,
	)
	if err != nil {
		return entities.TokenPair{}, fmt.Errorf("generate access token: %w", err)
	}

	return entities.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// CreateSession создаёт сессию пользователя и возвращает пару токенов.
func (s *service) CreateSession(
	ctx context.Context,
	userID int64,
) (entities.TokenPair, error) {
	sessionID := uuid.New()

	accessToken, err := s.tokenService.GenerateAccessToken(userID, sessionID)
	if err != nil {
		return entities.TokenPair{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken()
	if err != nil {
		return entities.TokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}

	session := entities.Session{
		ID:               sessionID,
		UserID:           userID,
		RefreshTokenHash: s.tokenService.HashRefreshToken(refreshToken),
		ExpiresAt:        s.tokenService.RefreshTokenExpiresAt(),
	}

	if err := s.sessionRepository.CreateSession(ctx, session); err != nil {
		return entities.TokenPair{}, fmt.Errorf("create session: %w", err)
	}

	return entities.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// ValidateSession проверяет токен доступа и активную сессию пользователя.
func (s *service) ValidateSession(
	ctx context.Context,
	accessToken string,
) (entities.Session, error) {
	claims, err := s.tokenService.ValidateAccessToken(accessToken)
	if err != nil {
		return entities.Session{}, entities.ErrInvalidAccessToken
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return entities.Session{}, entities.ErrInvalidAccessToken
	}

	session, err := s.sessionRepository.GetActiveSession(
		ctx,
		claims.SessionID,
	)
	if errors.Is(err, entities.ErrSessionNotFound) {
		return entities.Session{}, entities.ErrInvalidAccessToken
	}
	if err != nil {
		return entities.Session{}, fmt.Errorf("get active session: %w", err)
	}

	if session.UserID != userID {
		return entities.Session{}, entities.ErrInvalidAccessToken
	}

	return session, nil
}

// Logout завершает текущую сессию пользователя.
func (s *service) Logout(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionRepository.DeleteSession(ctx, sessionID)
	if errors.Is(err, entities.ErrSessionNotFound) {
		return entities.ErrInvalidAccessToken
	}
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}
