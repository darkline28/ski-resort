package instructors

import (
	"context"
	"errors"
	"log/slog"

	"github.com/darkline28/ski-resort/backend/internal/instructors/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
)

func instructorUser(ctx context.Context) (int, bool) {
	role, _ := middleware.RoleFromContext(ctx)
	id, ok := middleware.UserIDFromContext(ctx)
	return id, ok && role == "instructor"
}

func (h *Handler) GetInstructorCalendar(ctx context.Context, request api.GetInstructorCalendarRequestObject) (api.GetInstructorCalendarResponseObject, error) {
	userID, ok := instructorUser(ctx)
	if !ok {
		return api.GetInstructorCalendar403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Доступно только инструктору"}}, nil
	}
	calendar, err := h.service.GetCalendar(ctx, userID, request.Params.DateFrom.Time, request.Params.DateTo.Time)
	switch {
	case errors.Is(err, ErrInvalidCalendarRange):
		return api.GetInstructorCalendar400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse{Error: "invalid_input", Message: "Некорректный диапазон дат"}}, nil
	case errors.Is(err, ErrInstructorNotFound):
		return api.GetInstructorCalendar404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse{Error: "not_found", Message: "Инструктор не найден"}}, nil
	case err != nil:
		slog.ErrorContext(ctx, "load instructor calendar", "error", err)
		return api.GetInstructorCalendar500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse{Error: "internal_error", Message: "Внутренняя ошибка сервера"}}, nil
	}
	result := api.InstructorCalendar{
		Schedules: make([]api.AdminSchedule, 0, len(calendar.Schedules)),
		Bookings:  make([]api.AdminInstructorBooking, 0, len(calendar.Bookings)),
		TimeOff:   make([]api.InstructorTimeOff, 0, len(calendar.TimeOff)),
		Free:      make([]api.InstructorCalendarInterval, 0, len(calendar.Free)),
	}
	for _, interval := range calendar.Schedules {
		result.Schedules = append(result.Schedules, api.AdminSchedule{Id: interval.ID, StartsAt: interval.StartsAt, EndsAt: interval.EndsAt})
	}
	for _, booking := range calendar.Bookings {
		result.Bookings = append(result.Bookings, api.AdminInstructorBooking{Id: booking.ID, ClientName: booking.ClientName, ServiceName: booking.ServiceName, StartsAt: booking.StartsAt, EndsAt: booking.EndsAt, Status: api.AdminLessonStatus(booking.Status)})
	}
	for _, block := range calendar.TimeOff {
		result.TimeOff = append(result.TimeOff, timeOffResponse(block))
	}
	for _, interval := range calendar.Free {
		result.Free = append(result.Free, api.InstructorCalendarInterval{StartsAt: interval.StartsAt, EndsAt: interval.EndsAt})
	}
	return api.GetInstructorCalendar200JSONResponse(result), nil
}
