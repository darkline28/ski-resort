package rental

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"github.com/darkline28/ski-resort/backend/internal/rental/api"
	"log/slog"
)

// CreateEquipmentBooking implements [api.StrictServerInterface].
func (h *Handler) CreateEquipmentBooking(ctx context.Context, request api.CreateEquipmentBookingRequestObject) (api.CreateEquipmentBookingResponseObject, error) {

	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return api.CreateEquipmentBooking401JSONResponse{
			Error:   "unauthorized",
			Message: "Пользователь не авторизован",
		}, nil
	}

	role, ok := middleware.RoleFromContext(ctx)
	if !ok || role != "client" {
		return api.CreateEquipmentBooking403JSONResponse{
			Error:   "forbidden",
			Message: "Недостаточно прав",
		}, nil
	}

	if request.Body == nil {
		return api.CreateEquipmentBooking400JSONResponse{
			Error:   "invalid_input",
			Message: "Некорректные данные запроса",
		}, nil
	}

	params := CreateEquipmentBookingParams{
		StartsAt: request.Body.StartsAt,
		EndsAt:   request.Body.EndsAt,
		Items:    make([]RentalItemRequest, 0),
		Sets:     make([]RentalSetRequest, 0),
	}
	if request.Body.Items != nil {
		for _, item := range *request.Body.Items {
			params.Items = append(params.Items, RentalItemRequest{
				EquipmentID: item.EquipmentId,
				Size:        item.Size,
				Quantity:    item.Quantity,
			})
		}
	}
	if request.Body.Sets != nil {
		for _, set := range *request.Body.Sets {
			sizes := make([]RentalSetSize, 0, len(set.Sizes))

			for _, size := range set.Sizes {
				sizes = append(sizes, RentalSetSize{
					CategoryID: size.CategoryId,
					Size:       size.Size,
				})
			}

			params.Sets = append(params.Sets, RentalSetRequest{
				EquipmentSetID: set.EquipmentSetId,
				Quantity:       set.Quantity,
				Sizes:          sizes,
			})
		}
	}

	booking, err := h.service.CreateEquipmentBooking(
		ctx, userID, params,
	)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRentalInput),
			errors.Is(err, ErrInvalidRentalPeriod),
			errors.Is(err, ErrInvalidSetSizes):

			return api.CreateEquipmentBooking400JSONResponse{
				Error:   "invalid_input",
				Message: "Некорректные данные бронирования",
			}, nil

		case errors.Is(err, ErrEquipmentNotFound),
			errors.Is(err, ErrEquipmentSetNotFound):

			return api.CreateEquipmentBooking404JSONResponse{
				Error:   "not_found",
				Message: "Оборудование или комплект не найдены",
			}, nil

		case errors.Is(err, ErrEquipmentSetInactive):
			return api.CreateEquipmentBooking422JSONResponse{
				Error:   "equipment_inactive",
				Message: "Выбранный комплект недоступен",
			}, nil

		case errors.Is(err, ErrEquipmentUnavailable):
			return api.CreateEquipmentBooking409JSONResponse{
				Error:   "equipment_unavailable",
				Message: "Выбранное оборудование недоступно на указанный период",
			}, nil

		default:
			slog.ErrorContext(ctx,
				"failed to create equipment booking",
				"user_id", userID,
				"error", err,
			)

			return api.CreateEquipmentBooking500JSONResponse{
				Error:   "internal_error",
				Message: "Внутренняя ошибка сервера",
			}, nil
		}
	}
	response := api.CreateEquipmentBooking201JSONResponse{
		Id:         booking.ID,
		UserId:     booking.UserID,
		StartsAt:   booking.StartsAt,
		EndsAt:     booking.EndsAt,
		IssuedAt:   booking.IssuedAt,
		ReturnedAt: booking.ReturnedAt,
		Status:     api.EquipmentRentalStatus(booking.Status),
		TotalPrice: booking.TotalPrice,
		CreatedAt:  booking.CreatedAt,
		Items:      make([]api.EquipmentRentalItem, 0, len(booking.Items)),
		Sets:       make([]api.EquipmentRentalSet, 0, len(booking.Sets)),
	}

	for _, item := range booking.Items {
		response.Items = append(response.Items, api.EquipmentRentalItem{
			EquipmentUnitId: item.EquipmentUnitID,
			EquipmentId:     item.EquipmentID,
			Name:            item.Name,
			Size:            item.Size,
			BookedSetId:     item.BookedSetID,
			ItemTotalPrice:  item.ItemTotalPrice,
		})
	}

	for _, set := range booking.Sets {
		response.Sets = append(response.Sets, api.EquipmentRentalSet{
			Id:             set.ID,
			EquipmentSetId: set.EquipmentSetID,
			Name:           set.Name,
			TotalPrice:     set.TotalPrice,
		})
	}

	slog.InfoContext(ctx,
		"equipment booking created",
		"booking_id", booking.ID,
		"user_id", userID,
	)

	return response, nil
}
