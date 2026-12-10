package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func toAPIEquipmentSet(s *EquipmentSet) api.AdminEquipmentSetDetail {
	items := make([]api.AdminEquipmentSetItem, 0, len(s.Items))
	for _, item := range s.Items {
		items = append(items, api.AdminEquipmentSetItem{
			CategoryId:   item.CategoryID,
			CategoryName: item.CategoryName,
			Quantity:     item.Quantity,
		})
	}

	return api.AdminEquipmentSetDetail{
		Id:           s.ID,
		Name:         s.Name,
		Description:  s.Description,
		SportType:    api.AdminEquipmentSetDetailSportType(s.SportType),
		AgeGroup:     api.AdminEquipmentSetDetailAgeGroup(s.AgeGroup),
		PricePerHour: s.PricePerHour,
		IsActive:     s.IsActive,
		Items:        items,
	}
}

func toSetItems(items []api.AdminEquipmentSetItemRequest) []EquipmentSetItemParams {
	result := make([]EquipmentSetItemParams, 0, len(items))
	for _, item := range items {
		result = append(result, EquipmentSetItemParams{
			CategoryID: item.CategoryId,
			Quantity:   item.Quantity,
		})
	}
	return result
}

// EQUIPMENT SETS

func (h *Handler) CreateAdminEquipmentSet(ctx context.Context, request api.CreateAdminEquipmentSetRequestObject) (api.CreateAdminEquipmentSetResponseObject, error) {
	if !isAdmin(ctx) {
		return api.CreateAdminEquipmentSet403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.CreateAdminEquipmentSet400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	active := true
	if request.Body.IsActive != nil {
		active = *request.Body.IsActive
	}

	set, err := h.service.CreateEquipmentSet(ctx, CreateEquipmentSetParams{
		Name:         request.Body.Name,
		Description:  request.Body.Description,
		SportType:    string(request.Body.SportType),
		AgeGroup:     string(request.Body.AgeGroup),
		PricePerHour: request.Body.PricePerHour,
		IsActive:     active,
		Items:        toSetItems(request.Body.Items),
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.CreateAdminEquipmentSet400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidReference), errors.Is(err, ErrNotFound):
			return api.CreateAdminEquipmentSet404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.CreateAdminEquipmentSet409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.CreateAdminEquipmentSet500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.CreateAdminEquipmentSet201JSONResponse(toAPIEquipmentSet(set)), nil
}

func (h *Handler) UpdateAdminEquipmentSet(ctx context.Context, request api.UpdateAdminEquipmentSetRequestObject) (api.UpdateAdminEquipmentSetResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminEquipmentSet403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminEquipmentSet400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	params := UpdateEquipmentSetParams{
		Name:         request.Body.Name,
		Description:  request.Body.Description,
		PricePerHour: request.Body.PricePerHour,
		IsActive:     request.Body.IsActive,
	}

	if request.Body.SportType != nil {
		sportType := string(*request.Body.SportType)
		params.SportType = &sportType
	}
	if request.Body.AgeGroup != nil {
		ageGroup := string(*request.Body.AgeGroup)
		params.AgeGroup = &ageGroup
	}
	if request.Body.Items != nil {
		items := toSetItems(*request.Body.Items)
		params.Items = &items
	}

	set, err := h.service.UpdateEquipmentSet(ctx, request.Id, params)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.UpdateAdminEquipmentSet400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminEquipmentSet404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.UpdateAdminEquipmentSet409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminEquipmentSet500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminEquipmentSet200JSONResponse(toAPIEquipmentSet(set)), nil
}

func (h *Handler) DeleteAdminEquipmentSet(ctx context.Context, request api.DeleteAdminEquipmentSetRequestObject) (api.DeleteAdminEquipmentSetResponseObject, error) {
	if !isAdmin(ctx) {
		return api.DeleteAdminEquipmentSet403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	err := h.service.DeleteEquipmentSet(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.DeleteAdminEquipmentSet400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.DeleteAdminEquipmentSet404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.DeleteAdminEquipmentSet500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.DeleteAdminEquipmentSet204Response{}, nil
}
