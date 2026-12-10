package admin

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/admin/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
)

func toAPIRental(b *AdminEquipmentRental) api.AdminEquipmentRental {
	items := make([]api.AdminRentalItem, 0, len(b.Items))
	for _, item := range b.Items {
		items = append(items, api.AdminRentalItem{
			EquipmentUnitId: item.EquipmentUnitID,
			EquipmentId:     item.EquipmentID,
			Name:            item.Name,
			Size:            item.Size,
			BookedSetId:     item.BookedSetID,
			ItemTotalPrice:  item.ItemTotalPrice,
		})
	}

	sets := make([]api.AdminBookedRentalSet, 0, len(b.Sets))
	for _, set := range b.Sets {
		sets = append(sets, api.AdminBookedRentalSet{
			Id:             set.ID,
			EquipmentSetId: set.EquipmentSetID,
			Name:           set.Name,
			TotalPrice:     set.TotalPrice,
		})
	}

	return api.AdminEquipmentRental{
		Id:         b.ID,
		UserId:     b.UserID,
		ClientName: b.ClientName,
		StartsAt:   b.StartsAt,
		EndsAt:     b.EndsAt,
		IssuedAt:   b.IssuedAt,
		ReturnedAt: b.ReturnedAt,
		Status:     api.AdminRentalStatus(b.Status),
		TotalPrice: b.TotalPrice,
		CreatedAt:  b.CreatedAt,
		Items:      items,
		Sets:       sets,
	}
}

// EQUIPMENT BOOKINGS

func (h *Handler) GetAdminEquipmentBookings(ctx context.Context, request api.GetAdminEquipmentBookingsRequestObject) (api.GetAdminEquipmentBookingsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminEquipmentBookings403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	filter := EquipmentBookingFilter{UserID: request.Params.UserId}
	if request.Params.Status != nil {
		status := string(*request.Params.Status)
		filter.Status = &status
	}
	if request.Params.Date != nil {
		date := request.Params.Date.Time
		filter.Date = &date
	}

	bookings, err := h.service.GetEquipmentBookings(ctx, filter)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminEquipmentBookings400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminEquipmentBookings500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}

	result := make([]api.AdminEquipmentRental, 0, len(bookings))
	for _, booking := range bookings {
		result = append(result, toAPIRental(&booking))
	}
	return api.GetAdminEquipmentBookings200JSONResponse(result), nil
}

func (h *Handler) GetAdminOverdueRentals(ctx context.Context, request api.GetAdminOverdueRentalsRequestObject) (api.GetAdminOverdueRentalsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminOverdueRentals403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	bookings, err := h.service.GetOverdueRentals(ctx)
	if err != nil {
		return api.GetAdminOverdueRentals500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}

	result := make([]api.AdminEquipmentRental, 0, len(bookings))
	for _, booking := range bookings {
		result = append(result, toAPIRental(&booking))
	}
	return api.GetAdminOverdueRentals200JSONResponse(result), nil
}

func (h *Handler) GetAdminRentalConflicts(ctx context.Context, request api.GetAdminRentalConflictsRequestObject) (api.GetAdminRentalConflictsResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminRentalConflicts403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	conflicts, err := h.service.GetRentalConflicts(ctx)
	if err != nil {
		return api.GetAdminRentalConflicts500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}

	result := make([]api.AdminRentalConflict, 0, len(conflicts))
	for _, conflict := range conflicts {
		result = append(result, api.AdminRentalConflict{IssuedBookingId: conflict.IssuedBookingID, BlockedBookingId: conflict.BlockedBookingID, EquipmentUnitId: conflict.EquipmentUnitID, IsOverdue: conflict.IsOverdue, BlockedStartsAt: conflict.BlockedStartsAt})
	}
	return api.GetAdminRentalConflicts200JSONResponse(result), nil
}

func (h *Handler) GetAdminEquipmentBookingById(ctx context.Context, request api.GetAdminEquipmentBookingByIdRequestObject) (api.GetAdminEquipmentBookingByIdResponseObject, error) {
	if !isAdmin(ctx) {
		return api.GetAdminEquipmentBookingById403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}

	booking, err := h.service.GetEquipmentBookingByID(ctx, request.Id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.GetAdminEquipmentBookingById400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.GetAdminEquipmentBookingById404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		default:
			return api.GetAdminEquipmentBookingById500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.GetAdminEquipmentBookingById200JSONResponse(toAPIRental(booking)), nil
}

func (h *Handler) UpdateAdminEquipmentBooking(ctx context.Context, request api.UpdateAdminEquipmentBookingRequestObject) (api.UpdateAdminEquipmentBookingResponseObject, error) {
	if !isAdmin(ctx) {
		return api.UpdateAdminEquipmentBooking403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.UpdateAdminEquipmentBooking400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse{Error: "invalid_input", Message: "Отсутствует тело запроса"}}, nil
	}

	actorID, _ := middleware.UserIDFromContext(ctx)
	booking, err := h.service.UpdateEquipmentBookingStatus(ctx, actorID, request.Id, string(request.Body.Status))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			return api.UpdateAdminEquipmentBooking400JSONResponse{AdminBadRequestJSONResponse: api.AdminBadRequestJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrNotFound):
			return api.UpdateAdminEquipmentBooking404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
		case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrConflict):
			return api.UpdateAdminEquipmentBooking409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
		default:
			return api.UpdateAdminEquipmentBooking500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
		}
	}
	return api.UpdateAdminEquipmentBooking200JSONResponse(toAPIRental(booking)), nil
}

func (h *Handler) ReplaceRentalUnit(ctx context.Context, request api.ReplaceRentalUnitRequestObject) (api.ReplaceRentalUnitResponseObject, error) {
	if !isAdmin(ctx) {
		return api.ReplaceRentalUnit403JSONResponse{AdminForbiddenJSONResponse: api.AdminForbiddenJSONResponse{Error: "forbidden", Message: "Недостаточно прав"}}, nil
	}
	if request.Body == nil {
		return api.ReplaceRentalUnit400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(apiError(ErrInvalidInput))}, nil
	}
	actorID, _ := middleware.UserIDFromContext(ctx)
	booking, err := h.service.ReplaceRentalUnit(ctx, actorID, request.Id, request.Body.OldUnitId, request.Body.NewUnitId, request.Body.Reason)
	switch {
	case errors.Is(err, ErrInvalidInput):
		return api.ReplaceRentalUnit400JSONResponse{BackendBadRequestJSONResponse: api.BackendBadRequestJSONResponse(apiError(err))}, nil
	case errors.Is(err, ErrNotFound):
		return api.ReplaceRentalUnit404JSONResponse{AdminNotFoundJSONResponse: api.AdminNotFoundJSONResponse(apiError(err))}, nil
	case errors.Is(err, ErrConflict), errors.Is(err, ErrInvalidTransition):
		return api.ReplaceRentalUnit409JSONResponse{AdminConflictJSONResponse: api.AdminConflictJSONResponse(apiError(err))}, nil
	case err != nil:
		return api.ReplaceRentalUnit500JSONResponse{AdminInternalErrorJSONResponse: api.AdminInternalErrorJSONResponse(apiError(err))}, nil
	}
	return api.ReplaceRentalUnit200JSONResponse(toAPIRental(booking)), nil
}
