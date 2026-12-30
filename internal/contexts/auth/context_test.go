package authcontext

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAuthContext(t *testing.T) {
	t.Parallel()

	expectedData := AuthData{
		UserID:    1,
		SessionID: uuid.New(),
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := WithAuthData(t.Context(), expectedData)

		data, ok := FromContext(ctx)

		require.True(t, ok)
		require.Equal(t, expectedData, data)
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		data, ok := FromContext(t.Context())

		require.False(t, ok)
		require.Zero(t, data)
	})

	t.Run("parent context unchanged", func(t *testing.T) {
		t.Parallel()

		parentCtx := t.Context()
		ctx := WithAuthData(parentCtx, expectedData)

		data, ok := FromContext(parentCtx)

		require.False(t, ok)
		require.Zero(t, data)

		data, ok = FromContext(ctx)

		require.True(t, ok)
		require.Equal(t, expectedData, data)
	})
}
