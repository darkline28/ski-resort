package rental

import (
	"context"
	"errors"

	"github.com/darkline28/ski-resort/backend/internal/rental/api"
	"log/slog"
)

// GetEquipmentAvailability implements [api.StrictServerInterface].
func (h *Handler) GetEquipmentAvailability(ctx context.Context, request api.GetEquipmentAvailabilityRequestObject) (api.GetEquipmentAvailabilityResponseObject, error) {

	items, err := h.service.GetEquipmentAvailability(
		ctx,
		request.Params.StartsAt,
		request.Params.EndsAt,
		request.Params.EquipmentId,
	)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRentalPeriod),
			errors.Is(err, ErrInvalidRentalInput):

			return api.GetEquipmentAvailability400JSONResponse{
				Error:   "invalid_input",
				Message: "Некорректные параметры периода аренды",
			}, nil

		case errors.Is(err, ErrEquipmentNotFound):
			return api.GetEquipmentAvailability404JSONResponse{
				Error:   "equipment_not_found",
				Message: "Оборудование не найдено",
			}, nil

		default:
			slog.ErrorContext(ctx,
				"failed to get equipment availability",
				"error", err,
			)

			return api.GetEquipmentAvailability500JSONResponse{
				Error:   "internal_error",
				Message: "Внутренняя ошибка сервера",
			}, nil
		}
	}

	response := make([]api.EquipmentAvailability, 0, len(items))

	for _, item := range items {
		apiItem := api.EquipmentAvailability{
			EquipmentId:       item.EquipmentID,
			Size:              item.Size,
			AvailableQuantity: item.AvailableQuantity,
		}

		response = append(response, apiItem)
	}

	return api.GetEquipmentAvailability200JSONResponse(response), nil
}
