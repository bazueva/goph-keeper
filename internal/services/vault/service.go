package vault

import (
	"context"
	"fmt"

	"github.com/bazueva/goph-keeper/internal/domain/entities"
)

const (
	defaultArgonTime    = 3
	defaultArgonMemory  = 64 * 1024
	defaultArgonThreads = 4
	defaultArgonKeyLen  = 32

	vaultSaltSize    = 16
	encryptedKeySize = 60
)

// VaultRepository определяет методы работы с хранилищами.
type VaultRepository interface {
	Create(
		ctx context.Context,
		vault entities.Vault,
	) (entities.Vault, error)

	GetByUserID(
		ctx context.Context,
		userID int64,
	) (entities.Vault, error)
}

type service struct {
	vaultRepository VaultRepository
}

// NewService создаёт сервис управления хранилищами.
func NewService(vaultRepository VaultRepository) *service {
	return &service{
		vaultRepository: vaultRepository,
	}
}

// CreateVault создаёт хранилище пользователя.
func (s *service) CreateVault(
	ctx context.Context,
	userID int64,
	encryptedKey []byte,
	salt []byte,
) (entities.Vault, error) {
	if len(encryptedKey) != encryptedKeySize {
		return entities.Vault{}, entities.ErrInvalidEncryptedKey
	}

	if len(salt) != vaultSaltSize {
		return entities.Vault{}, entities.ErrInvalidVaultSalt
	}

	vault, err := s.vaultRepository.Create(ctx, entities.Vault{
		UserID:       userID,
		EncryptedKey: encryptedKey,
		Salt:         salt,
		ArgonTime:    defaultArgonTime,
		ArgonMemory:  defaultArgonMemory,
		ArgonThreads: defaultArgonThreads,
		ArgonKeyLen:  defaultArgonKeyLen,
	})
	if err != nil {
		return entities.Vault{}, fmt.Errorf("create vault: %w", err)
	}

	return vault, nil
}

// GetVault возвращает хранилище пользователя.
func (s *service) GetVault(
	ctx context.Context,
	userID int64,
) (entities.Vault, error) {
	return s.vaultRepository.GetByUserID(ctx, userID)
}
