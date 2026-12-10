package rental

import (
	"context"
	"github.com/jackc/pgx/v5"
	"time"
)

const availableUnitCondition = `
	eu.status = 'available'
	AND NOT EXISTS (
		SELECT 1
		FROM equipment_booking_items ebi
		JOIN equipment_bookings eb ON eb.id = ebi.booking_id
		WHERE ebi.equipment_unit_id = eu.id
		  AND (
			(eb.status = 'issued' AND eb.ends_at < statement_timestamp())
			OR (eb.status IN ('pending', 'confirmed', 'issued') AND eb.starts_at < $2 AND eb.ends_at > $1)
		  )
	)
`

// Выбираем свободные экземпляры и блокируем их до конца транзакции.
func (r *PostgresRepository) getAvailableUnits(ctx context.Context, tx pgx.Tx, equipmentID, categoryID *int, size string, quantity int, startsAt, endsAt time.Time, excludedIDs []int, sportType *string) ([]rentalUnit, error) {
	query := `
		SELECT
			eu.id,
			eu.equipment_id,
			e.name,
			eu.size,
			e.price_per_hour
		FROM equipment_units eu
		JOIN equipment e ON e.id = eu.equipment_id
		WHERE ` + availableUnitCondition + `
		  AND ($3::int IS NULL OR eu.equipment_id = $3)
		  AND ($4::int IS NULL OR e.category_id = $4)
		  AND ($8::text IS NULL OR e.sport_type IN ($8, 'universal'))
		  AND eu.size = $5
		  AND NOT (eu.id = ANY($6::int[]))
		ORDER BY EXISTS (
		    SELECT 1
		    FROM equipment_booking_items ebi
		    JOIN equipment_bookings eb ON eb.id = ebi.booking_id
		    WHERE ebi.equipment_unit_id = eu.id AND eb.status = 'issued'
		), eu.id
		LIMIT $7
		FOR UPDATE OF eu
	`

	rows, err := tx.Query(ctx, query, startsAt, endsAt, equipmentID, categoryID, size, excludedIDs, quantity, sportType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	units := make([]rentalUnit, 0, quantity)

	for rows.Next() {
		var unit rentalUnit

		err := rows.Scan(&unit.ID, &unit.EquipmentID, &unit.Name, &unit.Size, &unit.PricePerHour)
		if err != nil {
			return nil, err
		}

		units = append(units, unit)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(units) != quantity {
		return nil, ErrEquipmentUnavailable
	}

	return units, nil
}

// Проверяем доступность моделей по размерам на выбранный период.
func (r *PostgresRepository) GetEquipmentAvailability(ctx context.Context, startsAt, endsAt time.Time, equipmentID *int) ([]EquipmentAvailability, error) {
	if equipmentID != nil {
		var exists bool

		err := r.pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM equipment
				WHERE id = $1
			)`, *equipmentID).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrEquipmentNotFound
		}
	}

	query := `
		SELECT
			eu.equipment_id,
			eu.size,
			COUNT(*) FILTER (WHERE ` + availableUnitCondition + `) AS available_quantity
		FROM equipment_units eu
		WHERE ($3::int IS NULL OR eu.equipment_id = $3)
		GROUP BY eu.equipment_id, eu.size
		ORDER BY eu.equipment_id, eu.size
	`

	rows, err := r.pool.Query(ctx, query, startsAt, endsAt, equipmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]EquipmentAvailability, 0)

	for rows.Next() {
		var item EquipmentAvailability

		err := rows.Scan(&item.EquipmentID, &item.Size, &item.AvailableQuantity)
		if err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
