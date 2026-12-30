package token

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	t.Parallel()

	validConfig := Config{
		SecretKey:       strings.Repeat("a", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		Issuer:          "gophkeeper",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc, err := NewService(validConfig)

		require.NoError(t, err)
		require.NotNil(t, svc)
		require.Equal(t, []byte(validConfig.SecretKey), svc.secretKey)
		require.Equal(t, validConfig.AccessTokenTTL, svc.accessTokenTTL)
		require.Equal(t, validConfig.RefreshTokenTTL, svc.refreshTokenTTL)
		require.Equal(t, validConfig.Issuer, svc.issuer)
	})

	t.Run("invalid secret key", func(t *testing.T) {
		t.Parallel()

		cfg := validConfig
		cfg.SecretKey = strings.Repeat("a", 31)

		svc, err := NewService(cfg)

		require.EqualError(t, err, "secret key must be at least 32 bytes")
		require.Nil(t, svc)
	})

	t.Run("invalid access token TTL", func(t *testing.T) {
		t.Parallel()

		cfg := validConfig
		cfg.AccessTokenTTL = 0

		svc, err := NewService(cfg)

		require.EqualError(t, err, "access token TTL must be positive")
		require.Nil(t, svc)
	})

	t.Run("invalid refresh token TTL", func(t *testing.T) {
		t.Parallel()

		cfg := validConfig
		cfg.RefreshTokenTTL = cfg.AccessTokenTTL

		svc, err := NewService(cfg)

		require.EqualError(t, err, "refresh token TTL must be greater than access token TTL")
		require.Nil(t, svc)
	})

	t.Run("empty issuer", func(t *testing.T) {
		t.Parallel()

		cfg := validConfig
		cfg.Issuer = ""

		svc, err := NewService(cfg)

		require.EqualError(t, err, "issuer must not be empty")
		require.Nil(t, svc)
	})
}

func TestGenerateAccessToken(t *testing.T) {
	t.Parallel()

	cfg := Config{
		SecretKey:       strings.Repeat("a", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		Issuer:          "gophkeeper",
	}

	svc, err := NewService(cfg)
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		userID := int64(123)
		sessionID := uuid.New()

		before := time.Now().Truncate(time.Second)

		accessToken, err := svc.GenerateAccessToken(userID, sessionID)

		after := time.Now().Truncate(time.Second)

		require.NoError(t, err)
		require.NotEmpty(t, accessToken)

		claims := &Claims{}

		parsedToken, err := jwt.ParseWithClaims(
			accessToken,
			claims,
			func(token *jwt.Token) (any, error) {
				return []byte(cfg.SecretKey), nil
			},
			jwt.WithValidMethods([]string{
				jwt.SigningMethodHS256.Alg(),
			}),
			jwt.WithIssuer(cfg.Issuer),
			jwt.WithExpirationRequired(),
		)

		require.NoError(t, err)
		require.True(t, parsedToken.Valid)

		require.Equal(t, "123", claims.Subject)
		require.Equal(t, sessionID, claims.SessionID)
		require.Equal(t, cfg.Issuer, claims.Issuer)

		require.NotNil(t, claims.IssuedAt)
		require.NotNil(t, claims.ExpiresAt)

		require.False(t, claims.IssuedAt.Time.Before(before))
		require.False(t, claims.IssuedAt.Time.After(after))

		require.Equal(
			t,
			cfg.AccessTokenTTL,
			claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time),
		)
	})

	t.Run("invalid user ID", func(t *testing.T) {
		t.Parallel()

		accessToken, err := svc.GenerateAccessToken(0, uuid.New())

		require.EqualError(t, err, "invalid user ID")
		require.Empty(t, accessToken)
	})

	t.Run("invalid session ID", func(t *testing.T) {
		t.Parallel()

		accessToken, err := svc.GenerateAccessToken(123, uuid.Nil)

		require.EqualError(t, err, "invalid session ID")
		require.Empty(t, accessToken)
	})
}

func TestValidateAccessToken(t *testing.T) {
	t.Parallel()

	cfg := Config{
		SecretKey:       strings.Repeat("a", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		Issuer:          "gophkeeper",
	}

	svc, err := NewService(cfg)
	require.NoError(t, err)

	now := time.Now()
	sessionID := uuid.New()

	validClaims := Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "123",
			Issuer:    cfg.Issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.AccessTokenTTL)),
		},
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		accessToken, err := svc.GenerateAccessToken(123, sessionID)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.NoError(t, err)
		require.NotNil(t, claims)
		require.Equal(t, "123", claims.Subject)
		require.Equal(t, sessionID, claims.SessionID)
		require.Equal(t, cfg.Issuer, claims.Issuer)
	})

	t.Run("malformed token", func(t *testing.T) {
		t.Parallel()

		claims, err := svc.ValidateAccessToken("invalid-token")

		require.ErrorIs(t, err, jwt.ErrTokenMalformed)
		require.Nil(t, claims)
	})

	t.Run("invalid signature", func(t *testing.T) {
		t.Parallel()

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims)

		accessToken, err := token.SignedString(
			[]byte(strings.Repeat("b", 32)),
		)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
		require.Nil(t, claims)
	})

	t.Run("expired token", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.IssuedAt = jwt.NewNumericDate(now.Add(-time.Hour))
		tokenClaims.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.ErrorIs(t, err, jwt.ErrTokenExpired)
		require.Nil(t, claims)
	})

	t.Run("invalid signing method", func(t *testing.T) {
		t.Parallel()

		token := jwt.NewWithClaims(jwt.SigningMethodHS512, validClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
		require.Nil(t, claims)
	})

	t.Run("invalid issuer", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.Issuer = "another-service"

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.ErrorIs(t, err, jwt.ErrTokenInvalidIssuer)
		require.Nil(t, claims)
	})

	t.Run("missing expiration", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.ExpiresAt = nil

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.ErrorIs(t, err, jwt.ErrTokenRequiredClaimMissing)
		require.Nil(t, claims)
	})

	t.Run("invalid user ID", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.Subject = "invalid"

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.EqualError(t, err, "invalid user ID")
		require.Nil(t, claims)
	})

	t.Run("invalid session ID", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.SessionID = uuid.Nil

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.EqualError(t, err, "invalid session ID")
		require.Nil(t, claims)
	})

	t.Run("missing issued at", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.IssuedAt = nil

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.EqualError(t, err, "missing issued at")
		require.Nil(t, claims)
	})

	t.Run("issued at in future", func(t *testing.T) {
		t.Parallel()

		tokenClaims := validClaims
		tokenClaims.IssuedAt = jwt.NewNumericDate(now.Add(time.Minute))

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims)

		accessToken, err := token.SignedString(svc.secretKey)
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(accessToken)

		require.ErrorIs(t, err, jwt.ErrTokenUsedBeforeIssued)
		require.Nil(t, claims)
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	t.Parallel()

	svc, err := NewService(Config{
		SecretKey:       strings.Repeat("a", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		Issuer:          "gophkeeper",
	})
	require.NoError(t, err)

	t.Run("valid token", func(t *testing.T) {
		t.Parallel()

		refreshToken, err := svc.GenerateRefreshToken()

		require.NoError(t, err)
		require.Len(t, refreshToken, 43)

		data, err := base64.RawURLEncoding.DecodeString(refreshToken)

		require.NoError(t, err)
		require.Len(t, data, 32)
	})

	t.Run("different tokens", func(t *testing.T) {
		t.Parallel()

		firstToken, err := svc.GenerateRefreshToken()
		require.NoError(t, err)

		secondToken, err := svc.GenerateRefreshToken()
		require.NoError(t, err)

		require.NotEqual(t, firstToken, secondToken)
	})
}

func TestHashRefreshToken(t *testing.T) {
	t.Parallel()

	svc, err := NewService(Config{
		SecretKey:       strings.Repeat("a", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		Issuer:          "gophkeeper",
	})
	require.NoError(t, err)

	t.Run("valid hash", func(t *testing.T) {
		t.Parallel()

		hash := svc.HashRefreshToken("hello")

		require.Len(t, hash, 32)
		require.Equal(
			t,
			"2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
			hex.EncodeToString(hash),
		)
	})

	t.Run("same tokens", func(t *testing.T) {
		t.Parallel()

		firstHash := svc.HashRefreshToken("refresh-token")
		secondHash := svc.HashRefreshToken("refresh-token")

		require.Equal(t, firstHash, secondHash)
	})

	t.Run("different tokens", func(t *testing.T) {
		t.Parallel()

		firstHash := svc.HashRefreshToken("first-token")
		secondHash := svc.HashRefreshToken("second-token")

		require.NotEqual(t, firstHash, secondHash)
	})
}

func TestRefreshTokenExpiresAt(t *testing.T) {
	t.Parallel()

	cfg := Config{
		SecretKey:       strings.Repeat("a", 32),
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		Issuer:          "gophkeeper",
	}

	svc, err := NewService(cfg)
	require.NoError(t, err)

	before := time.Now()

	expiresAt := svc.RefreshTokenExpiresAt()

	after := time.Now()

	require.False(t, expiresAt.Before(
		before.Add(cfg.RefreshTokenTTL),
	))
	require.False(t, expiresAt.After(
		after.Add(cfg.RefreshTokenTTL),
	))
}
