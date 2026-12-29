// Package vault предоставляет gRPC-обработчики
// управления хранилищами пользователей.
package vault

import (
	"context"

	"github.com/bazueva/goph-keeper-proto/proto"
	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Application описывает методы приложения
// для управления хранилищами пользователей.
type Application interface {
	CreateVault(
		ctx context.Context,
		userID int64,
		encryptedKey []byte,
		salt []byte,
	) (entities.Vault, error)

	GetVault(
		ctx context.Context,
		userID int64,
	) (entities.Vault, error)
}

type handler struct {
	proto.UnimplementedVaultServiceServer
	application Application
}

// NewHandler создаёт обработчик управления хранилищами.
func NewHandler(app Application) *handler {
	return &handler{
		application: app,
	}
}

// CreateVault создаёт хранилище пользователя.
func (h *handler) CreateVault(
	ctx context.Context,
	req *proto.CreateVaultRequest,
) (*proto.CreateVaultResponse, error) {
	data, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	vault, err := h.application.CreateVault(
		ctx,
		data.UserID,
		req.GetEncryptedKey(),
		req.GetSalt(),
	)
	if err != nil {
		return nil, err
	}

	return &proto.CreateVaultResponse{
		VaultId:   vault.ID.String(),
		CreatedAt: timestamppb.New(vault.CreatedAt),
	}, nil
}

// GetVault возвращает хранилище текущего пользователя.
func (h *handler) GetVault(
	ctx context.Context,
	_ *proto.GetVaultRequest,
) (*proto.GetVaultResponse, error) {
	data, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	vault, err := h.application.GetVault(ctx, data.UserID)
	if err != nil {
		return nil, err
	}

	return &proto.GetVaultResponse{
		VaultId:      vault.ID.String(),
		EncryptedKey: vault.EncryptedKey,
		Salt:         vault.Salt,
		ArgonTime:    vault.ArgonTime,
		ArgonMemory:  vault.ArgonMemory,
		ArgonThreads: uint32(vault.ArgonThreads),
		ArgonKeyLen:  vault.ArgonKeyLen,
		CreatedAt:    timestamppb.New(vault.CreatedAt),
		UpdatedAt:    timestamppb.New(vault.UpdatedAt),
	}, nil
}
