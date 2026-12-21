package authcontext

import (
	"context"

	"github.com/google/uuid"
)

type contextKey struct{}

// AuthData содержит данные аутентифицированного пользователя.
type AuthData struct {
	UserID    int64
	SessionID uuid.UUID
}

// WithAuthData сохраняет данные аутентификации в контексте.
func WithAuthData(ctx context.Context, data AuthData) context.Context {
	return context.WithValue(ctx, contextKey{}, data)
}

// FromContext возвращает данные аутентификации из контекста.
func FromContext(ctx context.Context) (AuthData, bool) {
	data, ok := ctx.Value(contextKey{}).(AuthData)
	return data, ok
}
