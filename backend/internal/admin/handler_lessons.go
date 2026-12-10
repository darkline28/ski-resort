package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
)

func toAPILessonBooking(b *AdminLessonBooking) api.AdminLessonBooking {
	return api.AdminLessonBooking{
		Id:             b.ID,
		UserId:         b.UserID,
		ClientName:     b.ClientName,
		InstructorId:   b.InstructorID,
		InstructorName: b.InstructorName,
		ServiceId:      b.ServiceID,
		ServiceName:    b.ServiceName,
		StartsAt:       b.StartsAt,
		EndsAt:         b.EndsAt,
		Status:         api.AdminLessonStatus(b.Status),
		TotalPrice:     b.TotalPrice,
		CreatedAt:      b.CreatedAt,
	}
}

// LESSON BOOKINGS

func (h *Handler) GetAdminLessonBookings(ctx context.Context, request api.GetAdminLessonBookingsRequestObject) (api.GetAdminLessonBookingsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminLessonBookings403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	filter := LessonBookingFilter{
		UserID:       request.Params.UserId,
		InstructorID: request.Params.InstructorId,
	}
	if request.Params.Status != nil {
		status := string(*request.Params.Status)
		filter.Status = &status
	}
	if request.Params.Date != nil {
		date := request.Params.Date.Time
		filter.Date = &date
	}

	bookings, err := h.service.GetLessonBookings(ctx, filter)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminLessonBookings400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminLessonBookings500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}

	result := make([]api.AdminLessonBooking, 0, len(bookings))
	for _, booking := range bookings {
		result = append(result, toAPILessonBooking(&booking))
	}
	return api.GetAdminLessonBookings200JSONResponse(result), nil
}

func (h *Handler) GetAdminLessonBookingById(ctx context.Context, request api.GetAdminLessonBookingByIdRequestObject) (api.GetAdminLessonBookingByIdResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminLessonBookingById403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	booking, err := h.service.GetLessonBookingByID(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminLessonBookingById400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.GetAdminLessonBookingById404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminLessonBookingById500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.GetAdminLessonBookingById200JSONResponse(toAPILessonBooking(booking)), nil
}

func (h *Handler) UpdateAdminLessonBooking(ctx context.Context, request api.UpdateAdminLessonBookingRequestObject) (api.UpdateAdminLessonBookingResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminLessonBooking403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminLessonBooking400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	booking, err := h.service.UpdateLessonBookingStatus(ctx, request.Id, string(request.Body.Status))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.UpdateAdminLessonBooking400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminLessonBooking404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrConflict):
			return api.UpdateAdminLessonBooking409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminLessonBooking500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminLessonBooking200JSONResponse(toAPILessonBooking(booking)), nil
}
