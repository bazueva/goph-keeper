package vault

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/services/vault/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCreateVault(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	encryptedKey := make([]byte, 60)
	salt := []byte("1234567890123456")

	vault := entities.Vault{
		UserID:       userID,
		EncryptedKey: encryptedKey,
		Salt:         salt,
		ArgonTime:    3,
		ArgonMemory:  64 * 1024,
		ArgonThreads: 4,
		ArgonKeyLen:  32,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expectedVault := vault
		expectedVault.ID = uuid.New()
		expectedVault.CreatedAt = time.Now()
		expectedVault.UpdatedAt = expectedVault.CreatedAt

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		repository.EXPECT().
			Create(t.Context(), vault).
			Return(expectedVault, nil)

		result, err := service.CreateVault(
			t.Context(),
			userID,
			encryptedKey,
			salt,
		)

		require.NoError(t, err)
		require.Equal(t, expectedVault, result)
	})

	t.Run("invalid encrypted key", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name         string
			encryptedKey []byte
		}{
			{
				name: "empty key",
			},
			{
				name:         "key too short",
				encryptedKey: make([]byte, 59),
			},
			{
				name:         "key too long",
				encryptedKey: make([]byte, 61),
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				repository := mocks.NewVaultRepository(t)
				service := NewService(repository)

				result, err := service.CreateVault(
					t.Context(),
					userID,
					tt.encryptedKey,
					salt,
				)

				require.ErrorIs(t, err, entities.ErrInvalidEncryptedKey)
				require.Zero(t, result)
			})
		}
	})

	t.Run("invalid salt", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		result, err := service.CreateVault(
			t.Context(),
			userID,
			encryptedKey,
			[]byte("invalid-salt"),
		)

		require.ErrorIs(t, err, entities.ErrInvalidVaultSalt)
		require.Empty(t, result)

		repository.AssertNumberOfCalls(t, "Create", 0)
	})

	t.Run("vault already exists", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		repository.EXPECT().
			Create(t.Context(), vault).
			Return(entities.Vault{}, entities.ErrVaultAlreadyExists)

		result, err := service.CreateVault(
			t.Context(),
			userID,
			encryptedKey,
			salt,
		)

		require.ErrorIs(t, err, entities.ErrVaultAlreadyExists)
		require.Empty(t, result)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		expectedErr := errors.New("database error")

		repository.EXPECT().
			Create(t.Context(), vault).
			Return(entities.Vault{}, expectedErr)

		result, err := service.CreateVault(
			t.Context(),
			userID,
			encryptedKey,
			salt,
		)

		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "create vault: database error")
		require.Empty(t, result)
	})
}

func TestGetVault(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	now := time.Now().UTC()

	expectedVault := entities.Vault{
		ID:           uuid.New(),
		UserID:       userID,
		EncryptedKey: []byte("encrypted-key"),
		Salt:         []byte("1234567890123456"),
		ArgonTime:    3,
		ArgonMemory:  64 * 1024,
		ArgonThreads: 4,
		ArgonKeyLen:  32,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		repository.EXPECT().
			GetByUserID(ctx, userID).
			Return(expectedVault, nil)

		vault, err := service.GetVault(ctx, userID)

		require.NoError(t, err)
		require.Equal(t, expectedVault, vault)
	})

	t.Run("vault not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		repository.EXPECT().
			GetByUserID(ctx, userID).
			Return(entities.Vault{}, entities.ErrVaultNotFound)

		vault, err := service.GetVault(ctx, userID)

		require.ErrorIs(t, err, entities.ErrVaultNotFound)
		require.Zero(t, vault)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		repository := mocks.NewVaultRepository(t)
		service := NewService(repository)

		expectedErr := errors.New("database error")

		repository.EXPECT().
			GetByUserID(ctx, userID).
			Return(entities.Vault{}, expectedErr)

		vault, err := service.GetVault(ctx, userID)

		require.ErrorIs(t, err, expectedErr)
		require.Zero(t, vault)
	})
}
