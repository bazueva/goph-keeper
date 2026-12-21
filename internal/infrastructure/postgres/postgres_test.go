package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("canceled context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		cfg := Config{
			DSN:             "postgres://user:password@localhost:5432/gophkeeper",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: 30 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
			ConnectTimeout:  5 * time.Second,
		}

		db, err := New(ctx, cfg)

		require.ErrorIs(t, err, context.Canceled)
		require.Nil(t, db)
	})

	t.Run("invalid DSN", func(t *testing.T) {
		t.Parallel()

		cfg := Config{
			DSN:            "postgres://user:password@localhost:invalid/gophkeeper",
			ConnectTimeout: 5 * time.Second,
		}

		db, err := New(context.Background(), cfg)

		require.ErrorContains(t, err, "cannot parse")
		require.Nil(t, db)
	})
}
