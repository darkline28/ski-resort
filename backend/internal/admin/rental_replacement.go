package admin

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

func (s *Service) ReplaceRentalUnit(ctx context.Context, actorID, bookingID, oldUnitID, newUnitID int, reason string) (*AdminEquipmentRental, error) {
	reason = strings.TrimSpace(reason)
	if bookingID <= 0 || oldUnitID <= 0 || newUnitID <= 0 || oldUnitID == newUnitID || reason == "" || utf8.RuneCountInString(reason) > 500 || strings.ContainsRune(reason, 0) {
		return nil, ErrInvalidInput
	}
	return s.repo.ReplaceRentalUnit(ctx, actorID, bookingID, oldUnitID, newUnitID, reason)
}

func (r *PostgresRepository) ReplaceRentalUnit(ctx context.Context, actorID, bookingID, oldUnitID, newUnitID int, reason string) (*AdminEquipmentRental, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(82416310)"); err != nil {
		return nil, err
	}

	var status string
	var startsAt, endsAt, now time.Time
	err = tx.QueryRow(ctx, "SELECT status, starts_at, ends_at, statement_timestamp() FROM equipment_bookings WHERE id = $1 FOR UPDATE", bookingID).Scan(&status, &startsAt, &endsAt, &now)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if (status != "pending" && status != "confirmed") || !endsAt.After(now) {
		return nil, ErrInvalidTransition
	}

	var compatible bool
	query := `
		SELECT replacement.equipment_id = old.equipment_id
		   AND replacement.size = old.size AND replacement.status = 'available'
		   AND NOT EXISTS (
			   SELECT 1 FROM equipment_booking_items other
			   JOIN equipment_bookings b ON b.id = other.booking_id
			   WHERE other.equipment_unit_id = replacement.id
			     AND (b.id = $1 OR b.status = 'issued'
			          OR (b.status IN ('pending', 'confirmed') AND b.starts_at < $5 AND b.ends_at > $4))
		   )
		FROM equipment_booking_items item
		JOIN equipment_units old ON old.id = item.equipment_unit_id
		JOIN equipment_units replacement ON replacement.id = $3
		WHERE item.booking_id = $1 AND old.id = $2`
	err = tx.QueryRow(ctx, query, bookingID, oldUnitID, newUnitID, startsAt, endsAt).Scan(&compatible)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !compatible {
		return nil, ErrConflict
	}

	if _, err := tx.Exec(ctx, "UPDATE equipment_booking_items SET equipment_unit_id = $3 WHERE booking_id = $1 AND equipment_unit_id = $2", bookingID, oldUnitID, newUnitID); err != nil {
		return nil, dbError(err)
	}
	query = `
		INSERT INTO equipment_unit_history (equipment_unit_id, action, booking_id, reason, actor_user_id)
		VALUES ($1, 'replaced_out', $3, $4, $5), ($2, 'replaced_in', $3, $4, $5)`
	if _, err := tx.Exec(ctx, query, oldUnitID, newUnitID, bookingID, reason, actorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetEquipmentBookingByID(ctx, bookingID)
}
