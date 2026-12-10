package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func toAPIInstructor(i *Instructor) api.AdminInstructor {
	return api.AdminInstructor{
		Id:              i.ID,
		Name:            i.Name,
		Specialization:  i.Specialization,
		Description:     i.Description,
		ExperienceYears: i.ExperienceYears,
		ImageUrl:        i.ImageURL,
		IsActive:        i.IsActive,
	}
}

// INSTRUCTORS

func (h *Handler) GetAdminInstructors(ctx context.Context, request api.GetAdminInstructorsRequestObject) (api.GetAdminInstructorsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminInstructors403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	instructors, err := h.service.GetInstructors(ctx)
	if err != nil {
		return api.GetAdminInstructors500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}

	result := make([]api.AdminInstructor, 0, len(instructors))
	for _, instructor := range instructors {
		result = append(result, toAPIInstructor(&instructor))
	}
	return api.GetAdminInstructors200JSONResponse(result), nil
}

func (h *Handler) CreateAdminInstructor(ctx context.Context, request api.CreateAdminInstructorRequestObject) (api.CreateAdminInstructorResponseObject, error) {
	if !isAdmin(ctx) {
		return api.CreateAdminInstructor403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.CreateAdminInstructor400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	active := true
	if request.Body.IsActive != nil {
		active = *request.Body.IsActive
	}

	instructor, err := h.service.CreateInstructor(ctx, CreateInstructorParams{
		UserID: request.Body.UserId, Specialization: request.Body.Specialization,
		Description: request.Body.Description, ExperienceYears: request.Body.ExperienceYears,
		ImageURL: request.Body.ImageUrl, IsActive: active,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.CreateAdminInstructor400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidReference), errors.Is(err, ErrNotFound):
			return api.CreateAdminInstructor404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.CreateAdminInstructor409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.CreateAdminInstructor500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.CreateAdminInstructor201JSONResponse(toAPIInstructor(instructor)), nil
}

func (h *Handler) GetAdminInstructor(ctx context.Context, request api.GetAdminInstructorRequestObject) (api.GetAdminInstructorResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminInstructor403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	instructor, err := h.service.GetInstructor(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminInstructor400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.GetAdminInstructor404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminInstructor500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.GetAdminInstructor200JSONResponse(toAPIInstructor(instructor)), nil
}

func (h *Handler) UpdateAdminInstructor(ctx context.Context, request api.UpdateAdminInstructorRequestObject) (api.UpdateAdminInstructorResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminInstructor403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminInstructor400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	instructor, err := h.service.UpdateInstructor(ctx, request.Id, UpdateInstructorParams{
		Specialization: request.Body.Specialization, Description: request.Body.Description,
		ExperienceYears: request.Body.ExperienceYears, ImageURL: request.Body.ImageUrl,
		IsActive: request.Body.IsActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.UpdateAdminInstructor400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminInstructor404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.UpdateAdminInstructor409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminInstructor500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminInstructor200JSONResponse(toAPIInstructor(instructor)), nil
}

func (h *Handler) DeleteAdminInstructor(ctx context.Context, request api.DeleteAdminInstructorRequestObject) (api.DeleteAdminInstructorResponseObject, error) {
	if !isAdmin(ctx) {
		return api.DeleteAdminInstructor403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	err := h.service.DeleteInstructor(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.DeleteAdminInstructor400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.DeleteAdminInstructor404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.DeleteAdminInstructor500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.DeleteAdminInstructor204Response{}, nil
}

// INSTRUCTOR SERVICES

func (h *Handler) GetAdminInstructorServices(ctx context.Context, request api.GetAdminInstructorServicesRequestObject) (api.GetAdminInstructorServicesResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminInstructorServices403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	services, err := h.service.GetInstructorServices(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminInstructorServices400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.GetAdminInstructorServices404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminInstructorServices500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}

	result := make([]api.AdminService, 0, len(services))
	for _, service := range services {
		result = append(result, toAPIService(&service))
	}
	return api.GetAdminInstructorServices200JSONResponse(result), nil
}

func (h *Handler) AssignAdminInstructorService(ctx context.Context, request api.AssignAdminInstructorServiceRequestObject) (api.AssignAdminInstructorServiceResponseObject, error) {
	if !isAdmin(ctx) {
		return api.AssignAdminInstructorService403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.AssignAdminInstructorService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	if err := h.service.AssignInstructorService(ctx, request.Id, request.Body.ServiceId); err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.AssignAdminInstructorService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound), errors.Is(err, ErrInvalidReference):
			return api.AssignAdminInstructorService404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.AssignAdminInstructorService409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.AssignAdminInstructorService500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.AssignAdminInstructorService204Response{}, nil
}

func (h *Handler) RemoveAdminInstructorService(ctx context.Context, request api.RemoveAdminInstructorServiceRequestObject) (api.RemoveAdminInstructorServiceResponseObject, error) {
	if !isAdmin(ctx) {
		return api.RemoveAdminInstructorService403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	if err := h.service.RemoveInstructorService(ctx, request.Id, request.ServiceId); err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.RemoveAdminInstructorService400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.RemoveAdminInstructorService404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.RemoveAdminInstructorService500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.RemoveAdminInstructorService204Response{}, nil
}
