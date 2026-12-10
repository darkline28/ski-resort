package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func toAPISchedule(s *InstructorSchedule) api.AdminSchedule {
	return api.AdminSchedule{
		Id:       s.ID,
		StartsAt: s.StartsAt,
		EndsAt:   s.EndsAt,
	}
}

// INSTRUCTOR SCHEDULES

func (h *Handler) GetAdminInstructorSchedules(ctx context.Context, request api.GetAdminInstructorSchedulesRequestObject) (api.GetAdminInstructorSchedulesResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminInstructorSchedules403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	filter := ScheduleFilter{}
	if request.Params.DateFrom != nil {
		date := request.Params.DateFrom.Time
		filter.DateFrom = &date
	}
	if request.Params.DateTo != nil {
		date := request.Params.DateTo.Time
		filter.DateTo = &date
	}

	schedules, err := h.service.GetInstructorSchedules(ctx, request.Id, filter)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminInstructorSchedules400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.GetAdminInstructorSchedules404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminInstructorSchedules500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}

	result := make([]api.AdminSchedule, 0, len(schedules))
	for _, schedule := range schedules {
		result = append(result, toAPISchedule(&schedule))
	}
	return api.GetAdminInstructorSchedules200JSONResponse(result), nil
}

func (h *Handler) CreateAdminInstructorSchedule(ctx context.Context, request api.CreateAdminInstructorScheduleRequestObject) (api.CreateAdminInstructorScheduleResponseObject, error) {
	if !isAdmin(ctx) {
		return api.CreateAdminInstructorSchedule403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.CreateAdminInstructorSchedule400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	schedule, err := h.service.CreateInstructorSchedule(ctx, request.Id, CreateScheduleParams{
		StartsAt: request.Body.StartsAt,
		EndsAt:   request.Body.EndsAt,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.CreateAdminInstructorSchedule400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidReference), errors.Is(err, ErrNotFound):
			return api.CreateAdminInstructorSchedule404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.CreateAdminInstructorSchedule409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.CreateAdminInstructorSchedule500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.CreateAdminInstructorSchedule201JSONResponse(toAPISchedule(schedule)), nil
}

func (h *Handler) UpdateAdminInstructorSchedule(ctx context.Context, request api.UpdateAdminInstructorScheduleRequestObject) (api.UpdateAdminInstructorScheduleResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminInstructorSchedule403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminInstructorSchedule400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	schedule, err := h.service.UpdateInstructorSchedule(ctx, request.Id, request.ScheduleId, UpdateScheduleParams{
		StartsAt: request.Body.StartsAt,
		EndsAt:   request.Body.EndsAt,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrInvalidReference):
			return api.UpdateAdminInstructorSchedule400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminInstructorSchedule404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.UpdateAdminInstructorSchedule409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminInstructorSchedule500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminInstructorSchedule200JSONResponse(toAPISchedule(schedule)), nil
}

func (h *Handler) DeleteAdminInstructorSchedule(ctx context.Context, request api.DeleteAdminInstructorScheduleRequestObject) (api.DeleteAdminInstructorScheduleResponseObject, error) {
	if !isAdmin(ctx) {
		return api.DeleteAdminInstructorSchedule403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	err := h.service.DeleteInstructorSchedule(ctx, request.Id, request.ScheduleId)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.DeleteAdminInstructorSchedule400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.DeleteAdminInstructorSchedule404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrConflict):
			return api.DeleteAdminInstructorSchedule409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.DeleteAdminInstructorSchedule500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.DeleteAdminInstructorSchedule204Response{}, nil
}
