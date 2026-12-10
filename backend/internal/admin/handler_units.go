package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
)

func toAPIEquipmentUnit(u *EquipmentUnit) api.AdminEquipmentUnit {
	return api.AdminEquipmentUnit{
		Id:              u.ID,
		EquipmentId:     u.EquipmentID,
		InventoryNumber: u.InventoryNumber,
		Size:            u.Size,
		Status:          api.AdminUnitStatus(u.Status),
		CreatedAt:       u.CreatedAt,
	}
}

// EQUIPMENT UNITS

func (h *Handler) GetAdminEquipmentUnits(ctx context.Context, request api.GetAdminEquipmentUnitsRequestObject) (api.GetAdminEquipmentUnitsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminEquipmentUnits403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	units, err := h.service.GetEquipmentUnits(ctx, request.Params.EquipmentId)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminEquipmentUnits400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminEquipmentUnits500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}

	result := make([]api.AdminEquipmentUnit, 0, len(units))
	for _, unit := range units {
		result = append(result, toAPIEquipmentUnit(&unit))
	}
	return api.GetAdminEquipmentUnits200JSONResponse(result), nil
}

func (h *Handler) CreateAdminEquipmentUnit(ctx context.Context, request api.CreateAdminEquipmentUnitRequestObject) (api.CreateAdminEquipmentUnitResponseObject, error) {
	if !isAdmin(ctx) {
		return api.CreateAdminEquipmentUnit403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.CreateAdminEquipmentUnit400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	actorID, _ := middleware.UserIDFromContext(ctx)
	params := CreateEquipmentUnitParams{ActorID: actorID, EquipmentID: request.Body.EquipmentId, InventoryNumber: request.Body.InventoryNumber, Size: request.Body.Size, Status: string(request.Body.Status)}
	unit, err := h.service.CreateEquipmentUnit(ctx, params)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.CreateAdminEquipmentUnit400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidReference), errors.Is(err, ErrNotFound):
			return api.CreateAdminEquipmentUnit404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.CreateAdminEquipmentUnit409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.CreateAdminEquipmentUnit500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.CreateAdminEquipmentUnit201JSONResponse(toAPIEquipmentUnit(unit)), nil
}

func (h *Handler) UpdateAdminEquipmentUnit(ctx context.Context, request api.UpdateAdminEquipmentUnitRequestObject) (api.UpdateAdminEquipmentUnitResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminEquipmentUnit403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminEquipmentUnit400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	actorID, _ := middleware.UserIDFromContext(ctx)
	params := UpdateEquipmentUnitParams{
		ActorID:         actorID,
		Reason:          request.Body.Reason,
		InventoryNumber: request.Body.InventoryNumber,
		Size:            request.Body.Size,
	}
	if request.Body.Status != nil {
		status := string(*request.Body.Status)
		params.Status = &status
	}

	unit, err := h.service.UpdateEquipmentUnit(ctx, request.Id, params)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.UpdateAdminEquipmentUnit400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminEquipmentUnit404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.UpdateAdminEquipmentUnit409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminEquipmentUnit500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminEquipmentUnit200JSONResponse(toAPIEquipmentUnit(unit)), nil
}

func (h *Handler) GetEquipmentUnitHistory(ctx context.Context, request api.GetEquipmentUnitHistoryRequestObject) (api.GetEquipmentUnitHistoryResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetEquipmentUnitHistory403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	history, err := h.service.GetEquipmentUnitHistory(ctx, request.Id)
	switch {
	case errors.Is(err, ErrInvalidInput):
		return api.GetEquipmentUnitHistory400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(apiError(err))}, nil
	case errors.Is(err, ErrNotFound):
		return api.GetEquipmentUnitHistory404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
	case err != nil:
		return api.GetEquipmentUnitHistory500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}
	result := make(api.GetEquipmentUnitHistory200JSONResponse, 0, len(history))
	for _, event := range history {
		result = append(result, api.EquipmentUnitEvent{Id: event.ID, EquipmentUnitId: event.EquipmentUnitID, Action: event.Action, OccurredAt: event.OccurredAt, PreviousStatus: event.PreviousStatus, NewStatus: event.NewStatus, BookingId: event.BookingID, Reason: event.Reason, ActorUserId: event.ActorUserID})
	}
	return result, nil
}
