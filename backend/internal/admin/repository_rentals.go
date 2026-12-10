package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

// EQUIPMENT RENTALS

func (r *PostgresRepository) GetEquipmentBookingByID(ctx context.Context, id int) (*AdminEquipmentRental, error) {
	query := `
		SELECT eb.id, eb.user_id, u.name, eb.starts_at, eb.ends_at,
		       eb.issued_at, eb.returned_at,
		       eb.status, eb.total_price, eb.created_at
		FROM equipment_bookings eb
		JOIN users u ON u.id = eb.user_id
		WHERE eb.id = $1
	`

	var booking AdminEquipmentRental
	err := r.pool.QueryRow(ctx, query, id).Scan(&booking.ID, &booking.UserID, &booking.ClientName, &booking.StartsAt, &booking.EndsAt, &booking.IssuedAt, &booking.ReturnedAt, &booking.Status, &booking.TotalPrice, &booking.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get equipment booking: %w", err)
	}

	booking.Items = make([]RentalItem, 0)
	booking.Sets = make([]BookedRentalSet, 0)

	query = `
		SELECT ebi.equipment_unit_id, e.id, e.name, eu.size,
		       ebi.booked_set_id, ebi.item_total_price
		FROM equipment_booking_items ebi
		JOIN equipment_units eu ON eu.id = ebi.equipment_unit_id
		JOIN equipment e ON e.id = eu.equipment_id
		WHERE ebi.booking_id = $1
		ORDER BY ebi.id
	`

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("get rental items: %w", err)
	}

	for rows.Next() {
		var item RentalItem
		err = rows.Scan(&item.EquipmentUnitID, &item.EquipmentID, &item.Name, &item.Size, &item.BookedSetID, &item.ItemTotalPrice)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan rental item: %w", err)
		}
		booking.Items = append(booking.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("read rental items: %w", err)
	}

	query = `
		SELECT bes.id, bes.equipment_set_id, es.name, bes.total_price
		FROM booked_equipment_sets bes
		JOIN equipment_sets es ON es.id = bes.equipment_set_id
		WHERE bes.booking_id = $1
		ORDER BY bes.id
	`

	rows, err = r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("get booked equipment sets: %w", err)
	}

	for rows.Next() {
		var set BookedRentalSet
		err = rows.Scan(&set.ID, &set.EquipmentSetID, &set.Name, &set.TotalPrice)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan booked set: %w", err)
		}
		booking.Sets = append(booking.Sets, set)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("read booked sets: %w", err)
	}

	return &booking, nil
}

func (r *PostgresRepository) GetEquipmentBookings(ctx context.Context, filter EquipmentBookingFilter) ([]AdminEquipmentRental, error) {
	query := `
		SELECT id
		FROM equipment_bookings
		WHERE ($1::text IS NULL OR status = $1)
		  AND ($2::date IS NULL OR (starts_at AT TIME ZONE 'Europe/Moscow')::date = $2::date)
		  AND ($3::integer IS NULL OR user_id = $3)
		  AND (NOT $4::boolean OR (status = 'issued' AND ends_at < NOW()))
		ORDER BY starts_at DESC, id DESC
	`

	rows, err := r.pool.Query(ctx, query, filter.Status, filter.Date, filter.UserID, filter.OverdueOnly)
	if err != nil {
		return nil, fmt.Errorf("get equipment bookings: %w", err)
	}

	ids := make([]int, 0)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan equipment booking ID: %w", err)
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("read equipment booking IDs: %w", err)
	}

	bookings := make([]AdminEquipmentRental, 0, len(ids))
	for _, id := range ids {
		booking, err := r.GetEquipmentBookingByID(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !filter.OverdueOnly || booking.Status == "issued" {
			bookings = append(bookings, *booking)
		}
	}

	return bookings, nil
}

const activeEquipmentBookingCondition = `(b.status = 'issued' OR
	(b.status IN ('pending', 'confirmed') AND b.ends_at > statement_timestamp()))`

const rentalConflictsSQL = `
		SELECT issued.id AS issued_booking_id, blocked.id AS blocked_booking_id, issued_item.equipment_unit_id,
		       issued.ends_at < NOW() AS is_overdue, blocked.starts_at AS blocked_starts_at
		FROM equipment_bookings issued
		JOIN equipment_booking_items issued_item ON issued_item.booking_id = issued.id
		JOIN equipment_booking_items blocked_item ON blocked_item.equipment_unit_id = issued_item.equipment_unit_id
		JOIN equipment_bookings blocked ON blocked.id = blocked_item.booking_id
		WHERE issued.status = 'issued'
		  AND blocked.status IN ('pending', 'confirmed')
		  AND blocked.starts_at >= issued.starts_at
		  AND blocked.ends_at > NOW()
		  AND (issued.ends_at < NOW() OR blocked.starts_at < issued.ends_at)
	`

func (r *PostgresRepository) GetRentalConflicts(ctx context.Context) ([]RentalConflict, error) {
	query := rentalConflictsSQL + ` ORDER BY blocked_starts_at, blocked_booking_id, equipment_unit_id, issued_booking_id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get rental conflicts: %w", err)
	}
	defer rows.Close()

	conflicts := make([]RentalConflict, 0)
	for rows.Next() {
		var conflict RentalConflict
		if err := rows.Scan(&conflict.IssuedBookingID, &conflict.BlockedBookingID, &conflict.EquipmentUnitID, &conflict.IsOverdue, &conflict.BlockedStartsAt); err != nil {
			return nil, fmt.Errorf("scan rental conflict: %w", err)
		}
		conflicts = append(conflicts, conflict)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read rental conflicts: %w", err)
	}

	return conflicts, nil
}

func validRentalTransition(current, next string, startsAt, endsAt, now time.Time) bool {
	switch current {
	case "pending":
		return (next == "confirmed" && now.Before(endsAt)) || next == "cancelled"
	case "confirmed":
		return (next == "issued" && !now.Before(startsAt) && now.Before(endsAt)) ||
			(next == "cancelled" && now.Before(startsAt))
	case "issued":
		return next == "returned"
	}
	return false
}

func (r *PostgresRepository) UpdateEquipmentBookingStatus(ctx context.Context, actorID, id int, status string) (*AdminEquipmentRental, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(82416310)`); err != nil {
		return nil, err
	}

	var current string
	var startsAt, endsAt, now time.Time

	err = tx.QueryRow(ctx, `
		SELECT status, starts_at, ends_at, clock_timestamp()
		FROM equipment_bookings
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(&current, &startsAt, &endsAt, &now)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if !validRentalTransition(current, status, startsAt, endsAt, now) {
		return nil, ErrInvalidTransition
	}

	if status == "issued" || status == "confirmed" {
		var conflict bool

		err = tx.QueryRow(ctx, `
			SELECT NOT EXISTS (
				SELECT 1
				FROM equipment_booking_items
				WHERE booking_id = $1
			)
			OR EXISTS (
				SELECT 1
				FROM equipment_booking_items own
				JOIN equipment_units eu ON eu.id = own.equipment_unit_id
				WHERE own.booking_id = $1
				  AND (
					eu.status <> 'available'
					OR EXISTS (
						SELECT 1
						FROM equipment_booking_items other
						JOIN equipment_bookings eb ON eb.id = other.booking_id
						WHERE other.equipment_unit_id = own.equipment_unit_id
						  AND eb.id <> $1
						  AND (
							(eb.status = 'issued' AND ($4 = 'issued' OR eb.ends_at < $5))
							OR (
								eb.status IN ('pending', 'confirmed', 'issued')
								AND eb.starts_at < $3
								AND eb.ends_at > $2
							)
						  )
					)
				  )
			)
		`, id, startsAt, endsAt, status, now).Scan(&conflict)

		if err != nil {
			return nil, err
		}
		if conflict {
			return nil, ErrConflict
		}
	}

	_, err = tx.Exec(ctx, `
	UPDATE equipment_bookings
	SET status = $2::text,
		issued_at = CASE
			WHEN $2::text = 'issued' THEN $3::timestamptz
			ELSE issued_at
		END,
		returned_at = CASE
			WHEN $2::text = 'returned' THEN $3::timestamptz
			ELSE returned_at
		END
	WHERE id = $1`, id, status, now)

	if err != nil {
		return nil, dbError(err)
	}

	if status == "issued" || status == "returned" {
		query := `
			INSERT INTO equipment_unit_history (equipment_unit_id, action, occurred_at, booking_id, actor_user_id)
			SELECT equipment_unit_id, $2, $3, booking_id, NULLIF($4, 0)
			FROM equipment_booking_items WHERE booking_id = $1`
		if _, err := tx.Exec(ctx, query, id, status, now, actorID); err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetEquipmentBookingByID(ctx, id)
}
