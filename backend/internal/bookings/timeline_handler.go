package bookings

import (
	"context"
	"errors"
	"log/slog"

	"github.com/darkline28/ski-resort/backend/internal/bookings/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
)

func (h *Handler) GetMyBookingTimeline(ctx context.Context, request api.GetMyBookingTimelineRequestObject) (api.GetMyBookingTimelineResponseObject, error) {
	id, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return api.GetMyBookingTimeline401JSONResponse{Error: "unauthorized", Message: "Требуется авторизация"}, nil
	}
	role, ok := middleware.RoleFromContext(ctx)
	if !ok || role != "client" {
		return api.GetMyBookingTimeline403JSONResponse{Error: "forbidden", Message: "Доступно клиенту"}, nil
	}
	view := "upcoming"
	limit := 20
	offset := 0
	if request.Params.View != nil {
		view = string(*request.Params.View)
	}
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}
	if request.Params.Offset != nil {
		offset = *request.Params.Offset
	}
	bookings, err := h.service.GetMyBookingTimeline(ctx, id, view, limit, offset)
	if errors.Is(err, ErrInvalidBookingInput) {
		return api.GetMyBookingTimeline400JSONResponse{Error: "invalid_input", Message: "Некорректные параметры"}, nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "get booking timeline", "error", err)
		return api.GetMyBookingTimeline500JSONResponse{Error: "internal_error", Message: "Внутренняя ошибка сервера"}, nil
	}
	result := make([]api.BookingSummary, 0, len(bookings))
	for _, b := range bookings {
		result = append(result, api.BookingSummary{Id: b.ID, Title: b.Title, IssuedAt: b.IssuedAt, ReturnedAt: b.ReturnedAt, Kind: api.BookingSummaryKind(b.Kind), Status: b.Status, StartsAt: b.StartsAt, EndsAt: b.EndsAt, TotalPrice: b.TotalPrice})
	}
	return api.GetMyBookingTimeline200JSONResponse(result), nil
}
