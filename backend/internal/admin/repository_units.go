package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// EQUIPMENT UNITS

func (r *PostgresRepository) GetEquipmentUnits(ctx context.Context, equipmentID *int) ([]EquipmentUnit, error) {
	query := `
		SELECT id, equipment_id, inventory_number, size, status, created_at
		FROM equipment_units
		WHERE ($1::integer IS NULL OR equipment_id = $1)
		ORDER BY equipment_id, id
	`

	rows, err := r.pool.Query(ctx, query, equipmentID)
	if err != nil {
		return nil, fmt.Errorf("get equipment units: %w", err)
	}
	defer rows.Close()

	units := make([]EquipmentUnit, 0)
	for rows.Next() {
		var unit EquipmentUnit
		err := rows.Scan(&unit.ID, &unit.EquipmentID, &unit.InventoryNumber, &unit.Size, &unit.Status, &unit.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan equipment unit: %w", err)
		}
		units = append(units, unit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read equipment units: %w", err)
	}

	return units, nil
}

func (r *PostgresRepository) CreateEquipmentUnit(ctx context.Context, params CreateEquipmentUnitParams) (*EquipmentUnit, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO equipment_units (equipment_id, inventory_number, size, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, equipment_id, inventory_number, size, status, created_at
	`

	var unit EquipmentUnit
	err = tx.QueryRow(ctx, query, params.EquipmentID, params.InventoryNumber, params.Size, params.Status).Scan(&unit.ID, &unit.EquipmentID, &unit.InventoryNumber, &unit.Size, &unit.Status, &unit.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create equipment unit: %w", dbError(err))
	}

	if _, err := tx.Exec(ctx, "INSERT INTO equipment_unit_history (equipment_unit_id, action, new_status, actor_user_id) VALUES ($1, 'created', $2, NULLIF($3, 0))", unit.ID, unit.Status, params.ActorID); err != nil {
		return nil, err
	}
	return &unit, tx.Commit(ctx)
}

func (r *PostgresRepository) UpdateEquipmentUnit(ctx context.Context, id int, params UpdateEquipmentUnitParams) (*EquipmentUnit, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(82416310)`); err != nil {
		return nil, err
	}

	var previousStatus, previousSize string
	err = tx.QueryRow(ctx, "SELECT status, size FROM equipment_units WHERE id = $1 FOR UPDATE", id).Scan(&previousStatus, &previousSize)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	changingSize := params.Size != nil && *params.Size != previousSize
	disablingUnit := params.Status != nil && *params.Status != "available" && *params.Status != previousStatus
	if changingSize || disablingUnit {
		var reserved bool
		query := `SELECT EXISTS (
			SELECT 1 FROM equipment_booking_items i JOIN equipment_bookings b ON b.id = i.booking_id
			WHERE i.equipment_unit_id = $1 AND ` + activeEquipmentBookingCondition + `
		)`
		if err := tx.QueryRow(ctx, query, id).Scan(&reserved); err != nil {
			return nil, err
		}
		if reserved {
			return nil, ErrConflict
		}
	}

	query := `
		UPDATE equipment_units
		SET inventory_number = COALESCE($2, inventory_number),
			size = COALESCE($3, size),
			status = COALESCE($4, status)
		WHERE id = $1
		RETURNING id, equipment_id, inventory_number, size, status, created_at
	`

	var unit EquipmentUnit
	err = tx.QueryRow(ctx, query, id, params.InventoryNumber, params.Size, params.Status).Scan(&unit.ID, &unit.EquipmentID, &unit.InventoryNumber, &unit.Size, &unit.Status, &unit.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update equipment unit: %w", dbError(err))
	}

	if previousStatus != unit.Status {
		action := "status_changed"
		switch {
		case unit.Status == "maintenance":
			action = "maintenance_started"
		case previousStatus == "maintenance" && unit.Status == "available":
			action = "maintenance_completed"
		}
		query := `INSERT INTO equipment_unit_history (equipment_unit_id, action, previous_status, new_status, reason, actor_user_id)
			VALUES ($1, $2, $3, $4, $5, NULLIF($6, 0))`
		if _, err := tx.Exec(ctx, query, id, action, previousStatus, unit.Status, params.Reason, params.ActorID); err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &unit, nil
}
