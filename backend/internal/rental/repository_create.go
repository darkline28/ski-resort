package rental

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

// Создаём аренду в одной транзакции.
func (r *PostgresRepository) CreateEquipmentBooking(ctx context.Context, userID int, params CreateEquipmentBookingParams) (EquipmentRental, error) {
	hours := int(params.EndsAt.Sub(params.StartsAt).Hours())
	if hours <= 0 || params.EndsAt.Sub(params.StartsAt) != time.Duration(hours)*time.Hour {
		return EquipmentRental{}, ErrInvalidRentalInput
	}
	if len(params.Items) == 0 && len(params.Sets) == 0 {
		return EquipmentRental{}, ErrInvalidRentalInput
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return EquipmentRental{}, err
	}
	defer tx.Rollback(ctx)

	// Одна транзакция распределения оборудования за раз
	// Все операции выделения экземпляров должны соблюдать этот протокол
	_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(82416310)`)
	if err != nil {
		return EquipmentRental{}, err
	}

	var bookingID int

	err = tx.QueryRow(ctx, `
		INSERT INTO equipment_bookings (
			user_id, starts_at, ends_at, status, total_price
		)
		VALUES ($1, $2, $3, 'confirmed', 0)
		RETURNING id
	`, userID, params.StartsAt, params.EndsAt).Scan(&bookingID)
	if err != nil {
		return EquipmentRental{}, err
	}

	totalPrice := 0
	allocatedIDs := make([]int, 0)

	// Отдельные позиции оборудования.
	for _, item := range params.Items {
		if item.EquipmentID <= 0 || item.Quantity <= 0 || item.Size == "" {
			return EquipmentRental{}, ErrInvalidRentalInput
		}

		var exists bool
		err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM equipment WHERE id = $1
			)
		`, item.EquipmentID).Scan(&exists)
		if err != nil {
			return EquipmentRental{}, err
		}
		if !exists {
			return EquipmentRental{}, ErrEquipmentNotFound
		}

		units, err := r.getAvailableUnits(ctx, tx, &item.EquipmentID, nil, item.Size, item.Quantity,
			params.StartsAt, params.EndsAt, allocatedIDs, nil)
		if err != nil {
			return EquipmentRental{}, err
		}

		for _, unit := range units {
			itemPrice := unit.PricePerHour * hours

			_, err := tx.Exec(ctx, `
				INSERT INTO equipment_booking_items (
					booking_id, equipment_unit_id, item_total_price
				)
				VALUES ($1, $2, $3)`, bookingID, unit.ID, itemPrice)
			if err != nil {
				return EquipmentRental{}, err
			}

			totalPrice += itemPrice
			allocatedIDs = append(allocatedIDs, unit.ID)
		}
	}

	// Комплекты оборудования.
	for _, item := range params.Sets {
		if item.EquipmentSetID <= 0 || item.Quantity <= 0 {
			return EquipmentRental{}, ErrInvalidRentalInput
		}

		var set EquipmentSetInfo

		err := tx.QueryRow(ctx, `
	SELECT id, price_per_hour, is_active, sport_type
	FROM equipment_sets
	WHERE id = $1`, item.EquipmentSetID).Scan(
			&set.ID, &set.PricePerHour, &set.IsActive,
			&set.SportType,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return EquipmentRental{}, ErrEquipmentSetNotFound
			}
			return EquipmentRental{}, err
		}

		if !set.IsActive {
			return EquipmentRental{}, ErrEquipmentSetInactive
		}

		rows, err := tx.Query(ctx, `
			SELECT equipment_category_id, quantity
			FROM equipment_set_items
			WHERE equipment_set_id = $1
			ORDER BY equipment_category_id
		`, item.EquipmentSetID)
		if err != nil {
			return EquipmentRental{}, err
		}

		setItems := make([]EquipmentSetItem, 0)

		for rows.Next() {
			var setItem EquipmentSetItem

			err := rows.Scan(&setItem.CategoryID, &setItem.Quantity)
			if err != nil {
				rows.Close()
				return EquipmentRental{}, err
			}
			setItems = append(setItems, setItem)
		}

		err = rows.Err()
		rows.Close()
		if err != nil {
			return EquipmentRental{}, err
		}

		if len(setItems) == 0 {
			return EquipmentRental{}, ErrInvalidSetSizes
		}

		sizes := make(map[int]string)

		for _, selected := range item.Sizes {
			if selected.CategoryID <= 0 || selected.Size == "" {
				return EquipmentRental{}, ErrInvalidSetSizes
			}
			if _, exists := sizes[selected.CategoryID]; exists {
				return EquipmentRental{}, ErrInvalidSetSizes
			}
			sizes[selected.CategoryID] = selected.Size
		}

		// Для каждой категории комплекта должен быть указан ровно один размер.
		if len(sizes) != len(setItems) {
			return EquipmentRental{}, ErrInvalidSetSizes
		}

		for _, setItem := range setItems {
			if sizes[setItem.CategoryID] == "" {
				return EquipmentRental{}, ErrInvalidSetSizes
			}
		}

		// quantity = число одинаковых комплектов с выбранными размерами.
		for n := 0; n < item.Quantity; n++ {
			setPrice := set.PricePerHour * hours
			var bookedSetID int

			err := tx.QueryRow(ctx, `
				INSERT INTO booked_equipment_sets (
					booking_id, equipment_set_id, total_price
				)
				VALUES ($1, $2, $3)
				RETURNING id`, bookingID, item.EquipmentSetID, setPrice).Scan(&bookedSetID)
			if err != nil {
				return EquipmentRental{}, err
			}

			for _, setItem := range setItems {
				units, err := r.getAvailableUnits(
					ctx, tx,
					nil, &setItem.CategoryID,
					sizes[setItem.CategoryID],
					setItem.Quantity,
					params.StartsAt, params.EndsAt,
					allocatedIDs,
					&set.SportType,
				)
				if err != nil {
					return EquipmentRental{}, err
				}

				for _, unit := range units {
					_, err := tx.Exec(ctx, `
						INSERT INTO equipment_booking_items (
							booking_id,
							equipment_unit_id,
							booked_set_id
						)
						VALUES ($1, $2, $3)`, bookingID, unit.ID, bookedSetID)
					if err != nil {
						return EquipmentRental{}, err
					}

					allocatedIDs = append(allocatedIDs, unit.ID)
				}
			}

			totalPrice += setPrice
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE equipment_bookings
		SET total_price = $2
		WHERE id = $1`, bookingID, totalPrice)
	if err != nil {
		return EquipmentRental{}, err
	}

	result, err := loadEquipmentRental(ctx, tx, bookingID)
	if err != nil {
		return EquipmentRental{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return EquipmentRental{}, fmt.Errorf("commit equipment booking: %w", err)
	}

	return result, nil
}
