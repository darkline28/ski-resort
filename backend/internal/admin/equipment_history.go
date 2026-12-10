package admin

import (
	"context"
	"time"
)

type EquipmentUnitEvent struct {
	ID              int64
	EquipmentUnitID int
	Action          string
	OccurredAt      time.Time
	PreviousStatus  *string
	NewStatus       *string
	BookingID       *int
	Reason          *string
	ActorUserID     *int
}

func (s *Service) GetEquipmentUnitHistory(ctx context.Context, unitID int) ([]EquipmentUnitEvent, error) {
	if unitID <= 0 {
		return nil, ErrInvalidInput
	}
	return s.repo.GetEquipmentUnitHistory(ctx, unitID)
}

func (r *PostgresRepository) GetEquipmentUnitHistory(ctx context.Context, unitID int) ([]EquipmentUnitEvent, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM equipment_units WHERE id = $1)", unitID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	query := `
		SELECT id, equipment_unit_id, action, occurred_at, previous_status, new_status, booking_id, reason, actor_user_id
		FROM equipment_unit_history
		WHERE equipment_unit_id = $1 ORDER BY occurred_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, unitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]EquipmentUnitEvent, 0)
	for rows.Next() {
		var event EquipmentUnitEvent
		if err := rows.Scan(&event.ID, &event.EquipmentUnitID, &event.Action, &event.OccurredAt, &event.PreviousStatus, &event.NewStatus, &event.BookingID, &event.Reason, &event.ActorUserID); err != nil {
			return nil, err
		}
		result = append(result, event)
	}
	return result, rows.Err()
}
