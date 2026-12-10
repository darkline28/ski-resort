package instructors

import (
	"context"
	"errors"
	"log/slog"

	"github.com/darkline28/ski-resort/backend/internal/instructors/api"
)

func timeOffResponse(block TimeOff) api.InstructorTimeOff {
	return api.InstructorTimeOff{Id: block.ID, StartsAt: block.StartsAt, EndsAt: block.EndsAt, Reason: block.Reason}
}

func timeOffError(ctx context.Context, err error) api.Error {
	switch {
	case errors.Is(err, ErrInvalidTimeOff):
		return api.Error{Error: "invalid_input", Message: "Некорректный интервал или причина"}
	case errors.Is(err, ErrInstructorNotFound), errors.Is(err, ErrTimeOffNotFound):
		return api.Error{Error: "not_found", Message: "Ресурс не найден"}
	case errors.Is(err, ErrTimeOffConflict):
		return api.Error{Error: "conflict", Message: "Интервал недоступен"}
	default:
		slog.ErrorContext(ctx, "instructor time off", "error", err)
		return api.Error{Error: "internal_error", Message: "Внутренняя ошибка сервера"}
	}
}

func (h *Handler) ListInstructorTimeOff(ctx context.Context, request api.ListInstructorTimeOffRequestObject) (api.ListInstructorTimeOffResponseObject, error) {
	userID, ok := instructorUser(ctx)
	if !ok {
		return api.ListInstructorTimeOff403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse(api.Error{Error: "forbidden", Message: "Доступно только инструктору"})}, nil
	}
	blocks, err := h.service.GetTimeOff(ctx, userID)
	if err != nil {
		body := timeOffError(ctx, err)
		switch body.Error {
		case "invalid_input":
			return api.ListInstructorTimeOff400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(body)}, nil
		case "not_found":
			return api.ListInstructorTimeOff404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(body)}, nil
		case "conflict":
			return api.ListInstructorTimeOff409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(body)}, nil
		default:
			return api.ListInstructorTimeOff500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(body)}, nil
		}
	}
	result := make(api.ListInstructorTimeOff200JSONResponse, 0, len(blocks))
	for _, block := range blocks {
		result = append(result, timeOffResponse(block))
	}
	return result, nil
}

func (h *Handler) CreateInstructorTimeOff(ctx context.Context, request api.CreateInstructorTimeOffRequestObject) (api.CreateInstructorTimeOffResponseObject, error) {
	userID, ok := instructorUser(ctx)
	if !ok {
		return api.CreateInstructorTimeOff403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse(api.Error{Error: "forbidden", Message: "Доступно только инструктору"})}, nil
	}
	if request.Body == nil {
		return api.CreateInstructorTimeOff400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(timeOffError(ctx, ErrInvalidTimeOff))}, nil
	}
	block, err := h.service.SaveTimeOff(ctx, userID, 0, TimeOff{StartsAt: request.Body.StartsAt, EndsAt: request.Body.EndsAt, Reason: request.Body.Reason})
	if err != nil {
		body := timeOffError(ctx, err)
		switch body.Error {
		case "invalid_input":
			return api.CreateInstructorTimeOff400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(body)}, nil
		case "not_found":
			return api.CreateInstructorTimeOff404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(body)}, nil
		case "conflict":
			return api.CreateInstructorTimeOff409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(body)}, nil
		default:
			return api.CreateInstructorTimeOff500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(body)}, nil
		}
	}
	return api.CreateInstructorTimeOff201JSONResponse(timeOffResponse(block)), nil
}

func (h *Handler) UpdateInstructorTimeOff(ctx context.Context, request api.UpdateInstructorTimeOffRequestObject) (api.UpdateInstructorTimeOffResponseObject, error) {
	userID, ok := instructorUser(ctx)
	if !ok {
		return api.UpdateInstructorTimeOff403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse(api.Error{Error: "forbidden", Message: "Доступно только инструктору"})}, nil
	}
	if request.Body == nil || request.Id <= 0 {
		return api.UpdateInstructorTimeOff400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(timeOffError(ctx, ErrInvalidTimeOff))}, nil
	}
	block, err := h.service.SaveTimeOff(ctx, userID, request.Id, TimeOff{StartsAt: request.Body.StartsAt, EndsAt: request.Body.EndsAt, Reason: request.Body.Reason})
	if err != nil {
		body := timeOffError(ctx, err)
		switch body.Error {
		case "invalid_input":
			return api.UpdateInstructorTimeOff400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(body)}, nil
		case "not_found":
			return api.UpdateInstructorTimeOff404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(body)}, nil
		case "conflict":
			return api.UpdateInstructorTimeOff409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(body)}, nil
		default:
			return api.UpdateInstructorTimeOff500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(body)}, nil
		}
	}
	return api.UpdateInstructorTimeOff200JSONResponse(timeOffResponse(block)), nil
}

func (h *Handler) DeleteInstructorTimeOff(ctx context.Context, request api.DeleteInstructorTimeOffRequestObject) (api.DeleteInstructorTimeOffResponseObject, error) {
	userID, ok := instructorUser(ctx)
	if !ok {
		return api.DeleteInstructorTimeOff403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse(api.Error{Error: "forbidden", Message: "Доступно только инструктору"})}, nil
	}
	err := h.service.DeleteTimeOff(ctx, userID, request.Id)
	if err != nil {
		body := timeOffError(ctx, err)
		switch body.Error {
		case "invalid_input":
			return api.DeleteInstructorTimeOff400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(body)}, nil
		case "not_found":
			return api.DeleteInstructorTimeOff404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(body)}, nil
		case "conflict":
			return api.DeleteInstructorTimeOff409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(body)}, nil
		default:
			return api.DeleteInstructorTimeOff500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(body)}, nil
		}
	}
	return api.DeleteInstructorTimeOff204Response{}, nil
}
