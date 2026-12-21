package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const tokenSize = 32

type service struct {
	secretKey       []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	issuer          string
}

// NewService создаёт сервис генерации и проверки токенов.
func NewService(cfg Config) (*service, error) {
	if len(cfg.SecretKey) < 32 {
		return nil, errors.New("secret key must be at least 32 bytes")
	}

	if cfg.AccessTokenTTL <= 0 {
		return nil, errors.New("access token TTL must be positive")
	}

	if cfg.RefreshTokenTTL <= cfg.AccessTokenTTL {
		return nil, errors.New("refresh token TTL must be greater than access token TTL")
	}

	if strings.TrimSpace(cfg.Issuer) == "" {
		return nil, errors.New("issuer must not be empty")
	}

	return &service{
		secretKey:       []byte(cfg.SecretKey),
		accessTokenTTL:  cfg.AccessTokenTTL,
		refreshTokenTTL: cfg.RefreshTokenTTL,
		issuer:          cfg.Issuer,
	}, nil
}

// ValidateAccessToken проверяет подпись, срок действия
// и содержимое Access Token.
func (s *service) ValidateAccessToken(accessToken string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		accessToken,
		claims,
		func(token *jwt.Token) (any, error) {
			return s.secretKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return nil, fmt.Errorf("validate access token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid access token")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return nil, errors.New("invalid user ID")
	}

	if claims.SessionID == uuid.Nil {
		return nil, errors.New("invalid session ID")
	}

	if claims.IssuedAt == nil {
		return nil, errors.New("missing issued at")
	}

	return claims, nil
}

// GenerateAccessToken создаёт подписанный Access Token
func (s *service) GenerateAccessToken(
	userID int64,
	sessionID uuid.UUID,
) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user ID")
	}

	if sessionID == uuid.Nil {
		return "", errors.New("invalid session ID")
	}

	now := time.Now()

	claims := Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(s.secretKey)
}

// GenerateRefreshToken создаёт Refresh Token.
func (s *service) GenerateRefreshToken() (string, error) {
	data := make([]byte, tokenSize)

	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

// HashRefreshToken вычисляет SHA-256 хеш Refresh Token.
func (s *service) HashRefreshToken(refreshToken string) []byte {
	hash := sha256.Sum256([]byte(refreshToken))

	return hash[:]
}

// RefreshTokenExpiresAt возвращает время истечения нового Refresh Token.
func (s *service) RefreshTokenExpiresAt() time.Time {
	return time.Now().Add(s.refreshTokenTTL)
}
