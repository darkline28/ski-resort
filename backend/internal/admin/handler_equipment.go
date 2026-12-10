package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func toAPIEquipment(e *Equipment) api.AdminEquipment {
	return api.AdminEquipment{
		Id:           e.ID,
		CategoryId:   e.CategoryID,
		Name:         e.Name,
		Description:  e.Description,
		ImageUrl:     e.ImageURL,
		PricePerHour: e.PricePerHour,
		SportType:    e.SportType,
	}
}

// EQUIPMENT

func (h *Handler) CreateAdminEquipment(ctx context.Context, request api.CreateAdminEquipmentRequestObject) (api.CreateAdminEquipmentResponseObject, error) {
	if !isAdmin(ctx) {
		return api.CreateAdminEquipment403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.CreateAdminEquipment400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}
	equipment, err := h.service.CreateEquipment(ctx, CreateEquipmentParams{
		CategoryID:   request.Body.CategoryId,
		Name:         request.Body.Name,
		Description:  request.Body.Description,
		ImageURL:     request.Body.ImageUrl,
		PricePerHour: request.Body.PricePerHour,
		SportType:    request.Body.SportType,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.CreateAdminEquipment400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidReference), errors.Is(err, ErrNotFound):
			return api.CreateAdminEquipment404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.CreateAdminEquipment409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.CreateAdminEquipment500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.CreateAdminEquipment201JSONResponse(toAPIEquipment(equipment)), nil
}

func (h *Handler) UpdateAdminEquipment(ctx context.Context, request api.UpdateAdminEquipmentRequestObject) (api.UpdateAdminEquipmentResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminEquipment403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminEquipment400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	equipment, err := h.service.UpdateEquipment(ctx, request.Id, UpdateEquipmentParams{
		CategoryID:   request.Body.CategoryId,
		Name:         request.Body.Name,
		Description:  request.Body.Description,
		ImageURL:     request.Body.ImageUrl,
		PricePerHour: request.Body.PricePerHour,
		SportType:    request.Body.SportType,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.UpdateAdminEquipment400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminEquipment404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.UpdateAdminEquipment409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminEquipment500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminEquipment200JSONResponse(toAPIEquipment(equipment)), nil
}

func (h *Handler) DeleteAdminEquipment(ctx context.Context, request api.DeleteAdminEquipmentRequestObject) (api.DeleteAdminEquipmentResponseObject, error) {
	if !isAdmin(ctx) {
		return api.DeleteAdminEquipment403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	err := h.service.DeleteEquipment(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.DeleteAdminEquipment400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.DeleteAdminEquipment404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.DeleteAdminEquipment409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.DeleteAdminEquipment500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.DeleteAdminEquipment204Response{}, nil
}
