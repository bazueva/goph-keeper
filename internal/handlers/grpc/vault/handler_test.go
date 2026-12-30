package vault

import (
	"errors"
	"testing"
	"time"

	"github.com/bazueva/goph-keeper-proto/proto"
	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/handlers/grpc/vault/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCreateVault(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	vaultID := uuid.New()
	createdAt := time.Now().UTC()
	encryptedKey := []byte("encrypted-key")
	salt := []byte("1234567890123456")

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(entities.Vault{
				ID:        vaultID,
				CreatedAt: createdAt,
			}, nil)

		response, err := handler.CreateVault(ctx, &proto.CreateVaultRequest{
			EncryptedKey: encryptedKey,
			Salt:         salt,
		})

		require.NoError(t, err)
		require.Equal(t, &proto.CreateVaultResponse{
			VaultId:   vaultID.String(),
			CreatedAt: timestamppb.New(createdAt),
		}, response)
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.CreateVault(ctx, &proto.CreateVaultRequest{
			EncryptedKey: encryptedKey,
			Salt:         salt,
		})

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "CreateVault", 0)
	})

	t.Run("vault already exists", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(entities.Vault{}, entities.ErrVaultAlreadyExists)

		response, err := handler.CreateVault(ctx, &proto.CreateVaultRequest{
			EncryptedKey: encryptedKey,
			Salt:         salt,
		})

		require.ErrorIs(t, err, entities.ErrVaultAlreadyExists)
		require.Nil(t, response)
	})

	t.Run("invalid encrypted key", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(entities.Vault{}, entities.ErrInvalidEncryptedKey)

		response, err := handler.CreateVault(ctx, &proto.CreateVaultRequest{
			EncryptedKey: encryptedKey,
			Salt:         salt,
		})

		require.ErrorIs(t, err, entities.ErrInvalidEncryptedKey)
		require.Nil(t, response)
	})

	t.Run("invalid vault salt", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(entities.Vault{}, entities.ErrInvalidVaultSalt)

		response, err := handler.CreateVault(ctx, &proto.CreateVaultRequest{
			EncryptedKey: encryptedKey,
			Salt:         salt,
		})

		require.ErrorIs(t, err, entities.ErrInvalidVaultSalt)
		require.Nil(t, response)
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		expectedErr := errors.New("database error")

		application.EXPECT().
			CreateVault(ctx, userID, encryptedKey, salt).
			Return(entities.Vault{}, expectedErr)

		response, err := handler.CreateVault(ctx, &proto.CreateVaultRequest{
			EncryptedKey: encryptedKey,
			Salt:         salt,
		})

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, response)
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
		CreatedAt:    now.Add(-24 * time.Hour),
		UpdatedAt:    now,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			GetVault(ctx, userID).
			Return(expectedVault, nil)

		response, err := handler.GetVault(ctx, &proto.GetVaultRequest{})

		require.NoError(t, err)
		require.Equal(t, &proto.GetVaultResponse{
			VaultId:      expectedVault.ID.String(),
			EncryptedKey: expectedVault.EncryptedKey,
			Salt:         expectedVault.Salt,
			ArgonTime:    expectedVault.ArgonTime,
			ArgonMemory:  expectedVault.ArgonMemory,
			ArgonThreads: uint32(expectedVault.ArgonThreads),
			ArgonKeyLen:  expectedVault.ArgonKeyLen,
			CreatedAt:    timestamppb.New(expectedVault.CreatedAt),
			UpdatedAt:    timestamppb.New(expectedVault.UpdatedAt),
		}, response)
	})

	t.Run("auth data not found", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		response, err := handler.GetVault(ctx, &proto.GetVaultRequest{})

		require.ErrorIs(t, err, entities.ErrInvalidAccessToken)
		require.Nil(t, response)

		application.AssertNumberOfCalls(t, "GetVault", 0)
	})

	t.Run("vault not found", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		application.EXPECT().
			GetVault(ctx, userID).
			Return(entities.Vault{}, entities.ErrVaultNotFound)

		response, err := handler.GetVault(ctx, &proto.GetVaultRequest{})

		require.ErrorIs(t, err, entities.ErrVaultNotFound)
		require.Nil(t, response)
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		ctx := authcontext.WithAuthData(t.Context(), authcontext.AuthData{
			UserID: userID,
		})

		application := mocks.NewApplication(t)
		handler := NewHandler(application)

		expectedErr := errors.New("database error")

		application.EXPECT().
			GetVault(ctx, userID).
			Return(entities.Vault{}, expectedErr)

		response, err := handler.GetVault(ctx, &proto.GetVaultRequest{})

		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, response)
	})
}
