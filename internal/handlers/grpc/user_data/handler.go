// Package userdata предоставляет gRPC-обработчики
// управления приватными данными пользователей.
package userdata

import (
	"context"
	"fmt"

	"github.com/bazueva/goph-keeper-proto/proto"
	authcontext "github.com/bazueva/goph-keeper/internal/contexts/auth"
	"github.com/bazueva/goph-keeper/internal/domain/entities"
	"github.com/bazueva/goph-keeper/internal/pagination"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Application описывает методы управления данными пользователя.
type Application interface {
	CreateUserData(
		ctx context.Context,
		userID int64,
		dataType entities.UserDataType,
		encryptedData []byte,
		nonce []byte,
		binaryData []byte,
	) (entities.UserData, error)

	GetUserData(
		ctx context.Context,
		userID int64,
		dataID uuid.UUID,
	) (entities.UserData, error)

	ListUserData(
		ctx context.Context,
		userID int64,
		p *pagination.Pagination,
	) ([]entities.UserData, error)

	UpdateUserData(
		ctx context.Context,
		userID int64,
		req entities.UpdateUserDataRequest,
	) (entities.UserData, error)

	DeleteUserData(
		ctx context.Context,
		userID int64,
		req entities.DeleteUserDataRequest,
	) error
}

type handler struct {
	proto.UnimplementedUserDataServiceServer
	application Application
}

// NewHandler создаёт обработчик управления приватными данными.
func NewHandler(app Application) *handler {
	return &handler{
		application: app,
	}
}

// CreateUserData создаёт запись данных пользователя.
func (h *handler) CreateUserData(
	ctx context.Context,
	req *proto.CreateUserDataRequest,
) (*proto.CreateUserDataResponse, error) {
	authData, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	dataType, err := hydrateUserDataType(req.GetType())
	if err != nil {
		return nil, err
	}

	data, err := h.application.CreateUserData(
		ctx,
		authData.UserID,
		dataType,
		req.GetEncryptedData(),
		req.GetNonce(),
		req.GetBinaryData(),
	)
	if err != nil {
		return nil, err
	}

	return &proto.CreateUserDataResponse{
		UserDataId: data.ID.String(),
		Version:    data.Version,
		CreatedAt:  timestamppb.New(data.CreatedAt),
	}, nil
}

// GetUserData возвращает данные пользователя по идентификатору.
func (h *handler) GetUserData(
	ctx context.Context,
	req *proto.GetUserDataRequest,
) (*proto.GetUserDataResponse, error) {
	authData, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	dataID, err := uuid.Parse(req.GetUserDataId())
	if err != nil || dataID == uuid.Nil {
		return nil, entities.ErrInvalidUserDataID
	}

	data, err := h.application.GetUserData(
		ctx,
		authData.UserID,
		dataID,
	)
	if err != nil {
		return nil, err
	}

	dataType, err := hydrateProtoUserDataType(data.Type)
	if err != nil {
		return nil, err
	}

	return &proto.GetUserDataResponse{
		UserDataId:    data.ID.String(),
		Type:          dataType,
		EncryptedData: data.EncryptedData,
		Nonce:         data.Nonce,
		Version:       data.Version,
		CreatedAt:     timestamppb.New(data.CreatedAt),
		UpdatedAt:     timestamppb.New(data.UpdatedAt),
		BinaryData:    data.BinaryData,
	}, nil
}

// ListUserData список данных пользователя
func (h *handler) ListUserData(
	ctx context.Context,
	req *proto.ListUserDataRequest,
) (*proto.ListUserDataResponse, error) {
	authData, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	pagin := pagination.NewPagination(
		req.GetPage(),
		req.GetPerPage(),
	)

	userData, err := h.application.ListUserData(
		ctx,
		authData.UserID,
		pagin,
	)
	if err != nil {
		return nil, err
	}

	items := make([]*proto.UserDataListItem, 0, len(userData))

	for _, data := range userData {
		dataType, err := hydrateProtoUserDataType(data.Type)
		if err != nil {
			return nil, err
		}

		items = append(items, &proto.UserDataListItem{
			UserDataId:    data.ID.String(),
			Type:          dataType,
			EncryptedData: data.EncryptedData,
			Nonce:         data.Nonce,
			Version:       data.Version,
			CreatedAt:     timestamppb.New(data.CreatedAt),
			UpdatedAt:     timestamppb.New(data.UpdatedAt),
		})
	}

	return &proto.ListUserDataResponse{
		Items:      items,
		Page:       pagin.CurrentPage(),
		PerPage:    pagin.PerPage(),
		TotalItems: pagin.TotalItems(),
		TotalPages: pagin.TotalPages(),
	}, nil
}

// UpdateUserData обновляет запись пользователя.
func (h *handler) UpdateUserData(
	ctx context.Context,
	req *proto.UpdateUserDataRequest,
) (*proto.UpdateUserDataResponse, error) {
	authData, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	dataID, err := uuid.Parse(req.GetUserDataId())
	if err != nil || dataID == uuid.Nil {
		return nil, entities.ErrInvalidUserDataID
	}

	data, err := h.application.UpdateUserData(
		ctx,
		authData.UserID,
		entities.UpdateUserDataRequest{
			DataID:        dataID,
			Version:       req.GetVersion(),
			EncryptedData: req.GetEncryptedData(),
			Nonce:         req.GetNonce(),
			BinaryData:    req.GetBinaryData(),
		},
	)
	if err != nil {
		return nil, err
	}

	return &proto.UpdateUserDataResponse{
		UserDataId: data.ID.String(),
		Version:    data.Version,
		UpdatedAt:  timestamppb.New(data.UpdatedAt),
	}, nil
}

// DeleteUserData удаляет запись пользователя.
func (h *handler) DeleteUserData(
	ctx context.Context,
	req *proto.DeleteUserDataRequest,
) (*proto.DeleteUserDataResponse, error) {
	authData, ok := authcontext.FromContext(ctx)
	if !ok {
		return nil, entities.ErrInvalidAccessToken
	}

	dataID, err := uuid.Parse(req.GetUserDataId())
	if err != nil || dataID == uuid.Nil {
		return nil, entities.ErrInvalidUserDataID
	}

	err = h.application.DeleteUserData(
		ctx,
		authData.UserID,
		entities.DeleteUserDataRequest{
			DataID:  dataID,
			Version: req.GetVersion(),
		},
	)
	if err != nil {
		return nil, err
	}

	return &proto.DeleteUserDataResponse{}, nil
}

// hydrateUserDataType преобразует proto-тип в доменный тип.
func hydrateUserDataType(
	dataType proto.UserDataType,
) (entities.UserDataType, error) {
	switch dataType {
	case proto.UserDataType_USER_DATA_TYPE_CREDENTIALS:
		return entities.UserDataTypeCredentials, nil

	case proto.UserDataType_USER_DATA_TYPE_TEXT:
		return entities.UserDataTypeText, nil

	case proto.UserDataType_USER_DATA_TYPE_BINARY:
		return entities.UserDataTypeBinary, nil

	case proto.UserDataType_USER_DATA_TYPE_CARD:
		return entities.UserDataTypeCard, nil

	default:
		return "", entities.ErrInvalidUserDataType
	}
}

// hydrateProtoUserDataType преобразует доменный тип данных в proto-тип.
func hydrateProtoUserDataType(
	dataType entities.UserDataType,
) (proto.UserDataType, error) {
	switch dataType {
	case entities.UserDataTypeCredentials:
		return proto.UserDataType_USER_DATA_TYPE_CREDENTIALS, nil

	case entities.UserDataTypeText:
		return proto.UserDataType_USER_DATA_TYPE_TEXT, nil

	case entities.UserDataTypeBinary:
		return proto.UserDataType_USER_DATA_TYPE_BINARY, nil

	case entities.UserDataTypeCard:
		return proto.UserDataType_USER_DATA_TYPE_CARD, nil

	default:
		return proto.UserDataType_USER_DATA_TYPE_UNSPECIFIED,
			fmt.Errorf("unknown user data type: %s", dataType)
	}
}
