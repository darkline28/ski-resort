package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func toAPIService(s *ServiceModel) api.AdminService {
	return api.AdminService{
		Id:              s.ID,
		Name:            s.Name,
		Description:     s.Description,
		DurationMinutes: s.DurationMinutes,
		Price:           s.Price,
		IsActive:        s.IsActive,
	}
}

// CLIENTS

func (h *Handler) GetAdminClients(ctx context.Context, request api.GetAdminClientsRequestObject) (api.GetAdminClientsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminClients403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	clients, err := h.service.GetClients(ctx)
	if err != nil {
		return api.GetAdminClients500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}

	result := make([]api.AdminClient, 0, len(clients))
	for _, client := range clients {
		result = append(result, api.AdminClient{Id: client.ID, Name: client.Name, Email: client.Email, Phone: client.Phone})
	}
	return api.GetAdminClients200JSONResponse(result), nil
}

// SERVICES

func (h *Handler) GetAdminServices(ctx context.Context, request api.GetAdminServicesRequestObject) (api.GetAdminServicesResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminServices403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	services, err := h.service.GetServices(ctx)
	if err != nil {
		return api.GetAdminServices500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}

	result := make([]api.AdminService, 0, len(services))
	for _, service := range services {
		result = append(result, toAPIService(&service))
	}
	return api.GetAdminServices200JSONResponse(result), nil
}

func (h *Handler) GetAdminService(ctx context.Context, request api.GetAdminServiceRequestObject) (api.GetAdminServiceResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminService403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	service, err := h.service.GetService(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.GetAdminService404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminService500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.GetAdminService200JSONResponse(toAPIService(service)), nil
}

func (h *Handler) CreateAdminService(ctx context.Context, request api.CreateAdminServiceRequestObject) (api.CreateAdminServiceResponseObject, error) {
	if !isAdmin(ctx) {
		return api.CreateAdminService403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.CreateAdminService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	active := true
	if request.Body.IsActive != nil {
		active = *request.Body.IsActive
	}

	service, err := h.service.CreateService(ctx, CreateServiceParams{
		Name: request.Body.Name, Description: request.Body.Description,
		DurationMinutes: request.Body.DurationMinutes, Price: request.Body.Price, IsActive: active,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.CreateAdminService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.CreateAdminService409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.CreateAdminService500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.CreateAdminService201JSONResponse(toAPIService(service)), nil
}

func (h *Handler) UpdateAdminService(ctx context.Context, request api.UpdateAdminServiceRequestObject) (api.UpdateAdminServiceResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminService403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	service, err := h.service.UpdateService(ctx, request.Id, UpdateServiceParams{
		Name: request.Body.Name, Description: request.Body.Description,
		DurationMinutes: request.Body.DurationMinutes, Price: request.Body.Price, IsActive: request.Body.IsActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.UpdateAdminService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminService404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.UpdateAdminService409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminService500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminService200JSONResponse(toAPIService(service)), nil
}

func (h *Handler) DeleteAdminService(ctx context.Context, request api.DeleteAdminServiceRequestObject) (api.DeleteAdminServiceResponseObject, error) {
	if !isAdmin(ctx) {
		return api.DeleteAdminService403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	err := h.service.DeleteService(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.DeleteAdminService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.DeleteAdminService404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.DeleteAdminService500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.DeleteAdminService204Response{}, nil
}
