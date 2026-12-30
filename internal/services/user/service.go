package user

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var loginPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,64}$`)

// UserRepository определяет методы работы с пользователями.
type UserRepository interface {
	CreateUser(ctx context.Context, login, passwordHash string) (int64, error)
	GetUserByLogin(ctx context.Context, login string) (entities.User, error)
	UpdateLastLoginAt(ctx context.Context, userID int64) error
}

type service struct {
	userRepository UserRepository

	logger *zap.Logger
}

// NewService создаёт сервис управления пользователями.
func NewService(userRepository UserRepository, logger *zap.Logger) *service {
	return &service{
		userRepository: userRepository,
		logger:         logger,
	}
}

// CreateUser проверяет входные данные, хеширует пароль
// и создаёт нового пользователя.
func (s *service) CreateUser(
	ctx context.Context,
	login string,
	password string,
) (int64, error) {
	if err := validateLogin(login); err != nil {
		return 0, err
	}

	if err := validatePassword(password); err != nil {
		return 0, err
	}

	if utf8.RuneCountInString(password) < 12 {
		return 0, entities.ErrInvalidPassword
	}

	login = normalizeLogin(login)

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}

	userID, err := s.userRepository.CreateUser(
		ctx,
		login,
		string(passwordHash),
	)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}

	return userID, nil
}

// Authenticate проверяет учётные данные пользователя
// и возвращает его идентификатор.
func (s *service) Authenticate(
	ctx context.Context,
	login string,
	password string,
) (int64, error) {
	if err := validateLogin(login); err != nil {
		return 0, entities.ErrInvalidCredentials
	}

	if err := validatePassword(password); err != nil {
		return 0, entities.ErrInvalidCredentials
	}

	login = normalizeLogin(login)

	user, err := s.userRepository.GetUserByLogin(ctx, login)
	if errors.Is(err, entities.ErrUserNotFound) {
		return 0, entities.ErrInvalidCredentials
	}
	if err != nil {
		return 0, fmt.Errorf("get user by login: %w", err)
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return 0, entities.ErrInvalidCredentials
	}
	if err != nil {
		return 0, fmt.Errorf("compare password: %w", err)
	}

	if err := s.userRepository.UpdateLastLoginAt(ctx, user.ID); err != nil {
		s.logger.Error(
			"Failed to update last login at",
			zap.Int64("user_id", user.ID),
			zap.Error(err),
		)
	}

	return user.ID, nil
}

func validateLogin(login string) error {
	if !loginPattern.MatchString(login) {
		return entities.ErrInvalidLogin
	}

	return nil
}

func validatePassword(password string) error {
	if password == "" || len(password) > 72 {
		return entities.ErrInvalidPassword
	}

	return nil
}

func normalizeLogin(login string) string {
	return strings.ToLower(login)
}
