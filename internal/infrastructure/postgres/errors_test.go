package postgres

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestIsUniqueViolation(t *testing.T) {
	t.Parallel()

	const constraintName = "users_login_key"

	t.Run("unique violation", func(t *testing.T) {
		t.Parallel()

		err := &pgconn.PgError{
			Code:           "23505",
			ConstraintName: constraintName,
		}

		require.True(t, IsUniqueViolation(err, constraintName))
	})

	t.Run("wrapped unique violation", func(t *testing.T) {
		t.Parallel()

		err := fmt.Errorf("database error: %w", &pgconn.PgError{
			Code:           "23505",
			ConstraintName: constraintName,
		})

		require.True(t, IsUniqueViolation(err, constraintName))
	})

	t.Run("another constraint", func(t *testing.T) {
		t.Parallel()

		err := &pgconn.PgError{
			Code:           "23505",
			ConstraintName: "users_pkey",
		}

		require.False(t, IsUniqueViolation(err, constraintName))
	})

	t.Run("another error code", func(t *testing.T) {
		t.Parallel()

		err := &pgconn.PgError{
			Code:           "23503",
			ConstraintName: constraintName,
		}

		require.False(t, IsUniqueViolation(err, constraintName))
	})

	t.Run("not postgres error", func(t *testing.T) {
		t.Parallel()

		err := errors.New("database error")

		require.False(t, IsUniqueViolation(err, constraintName))
	})

	t.Run("nil error", func(t *testing.T) {
		t.Parallel()

		require.False(t, IsUniqueViolation(nil, constraintName))
	})
}
