package rental

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

type rentalQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func loadEquipmentRental(ctx context.Context, db rentalQuerier, bookingID int) (EquipmentRental, error) {
	query := `
		SELECT
			id, user_id, starts_at, ends_at,
			issued_at, returned_at,
			status, total_price, created_at
		FROM equipment_bookings
		WHERE id = $1`
	var rental EquipmentRental

	err := db.QueryRow(ctx, query, bookingID).Scan(&rental.ID, &rental.UserID, &rental.StartsAt,
		&rental.EndsAt, &rental.IssuedAt, &rental.ReturnedAt, &rental.Status, &rental.TotalPrice, &rental.CreatedAt)
	if err != nil {
		return EquipmentRental{}, err
	}

	rental.Items = make([]RentalItem, 0)
	rental.Sets = make([]BookedRentalSet, 0)

	query = `
		SELECT
			ebi.equipment_unit_id,
			e.id,
			e.name,
			eu.size,
			ebi.booked_set_id,
			ebi.item_total_price
		FROM equipment_booking_items ebi
		JOIN equipment_units eu ON eu.id = ebi.equipment_unit_id
		JOIN equipment e ON e.id = eu.equipment_id
		WHERE ebi.booking_id = $1
		ORDER BY ebi.id`

	rows, err := db.Query(ctx, query, bookingID)
	if err != nil {
		return EquipmentRental{}, err
	}

	for rows.Next() {
		var item RentalItem

		err := rows.Scan(&item.EquipmentUnitID, &item.EquipmentID, &item.Name,
			&item.Size, &item.BookedSetID, &item.ItemTotalPrice,
		)
		if err != nil {
			rows.Close()
			return EquipmentRental{}, err
		}

		rental.Items = append(rental.Items, item)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return EquipmentRental{}, err
	}

	query = `
		SELECT
			bes.id,
			bes.equipment_set_id,
			es.name,
			bes.total_price
		FROM booked_equipment_sets bes
		JOIN equipment_sets es ON es.id = bes.equipment_set_id
		WHERE bes.booking_id = $1
		ORDER BY bes.id`

	rows, err = db.Query(ctx, query, bookingID)
	if err != nil {
		return EquipmentRental{}, err
	}

	for rows.Next() {
		var set BookedRentalSet

		err := rows.Scan(&set.ID, &set.EquipmentSetID, &set.Name, &set.TotalPrice)
		if err != nil {
			rows.Close()
			return EquipmentRental{}, err
		}

		rental.Sets = append(rental.Sets, set)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return EquipmentRental{}, err
	}

	return rental, nil
}

func (r *PostgresRepository) GetEquipmentBookingByID(ctx context.Context, bookingID int) (EquipmentRental, error) {
	return loadEquipmentRental(ctx, r.pool, bookingID)
}

func (r *PostgresRepository) GetMyEquipmentBookings(ctx context.Context, userID int, status *string) ([]EquipmentRental, error) {
	query := `
		SELECT id
		FROM equipment_bookings
		WHERE user_id = $1
		  AND ($2::text IS NULL OR status = $2)
		ORDER BY created_at DESC, id DESC
	`

	rows, err := r.pool.Query(ctx, query, userID, status)
	if err != nil {
		return nil, err
	}

	bookingIDs := make([]int, 0)

	for rows.Next() {
		var id int

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}

		bookingIDs = append(bookingIDs, id)
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}

	result := make([]EquipmentRental, 0, len(bookingIDs))

	for _, id := range bookingIDs {
		rental, err := r.GetEquipmentBookingByID(ctx, id)
		if err != nil {
			return nil, err
		}

		result = append(result, rental)
	}

	return result, nil
}

func (r *PostgresRepository) CancelEquipmentBooking(ctx context.Context, bookingID, userID int) (EquipmentRental, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return EquipmentRental{}, err
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(82416310)`); err != nil {
		return EquipmentRental{}, err
	}

	var id int

	err = tx.QueryRow(ctx, `
		UPDATE equipment_bookings
		SET status = 'cancelled'
		WHERE id = $1
		  AND user_id = $2
		  AND status IN ('pending', 'confirmed')
		  AND starts_at > clock_timestamp()
		RETURNING id`, bookingID, userID).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return EquipmentRental{}, ErrRentalCannotCancel
		}
		return EquipmentRental{}, err
	}

	rental, err := loadEquipmentRental(ctx, tx, id)
	if err != nil {
		return EquipmentRental{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return EquipmentRental{}, err
	}

	return rental, nil
}
