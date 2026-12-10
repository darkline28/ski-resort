package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// EQUIPMENT SETS

func (r *PostgresRepository) CreateEquipmentSet(ctx context.Context, params CreateEquipmentSetParams) (*EquipmentSet, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create equipment set: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO equipment_sets (name, description, sport_type, age_group, price_per_hour, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var id int
	err = tx.QueryRow(ctx, query, params.Name, params.Description, params.SportType, params.AgeGroup, params.PricePerHour, params.IsActive).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create equipment set: %w", dbError(err))
	}

	for _, item := range params.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO equipment_set_items (equipment_set_id, equipment_category_id, quantity)
			VALUES ($1, $2, $3)
		`, id, item.CategoryID, item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("create equipment set item: %w", dbError(err))
		}
	}

	var set EquipmentSet
	err = tx.QueryRow(ctx, `
		SELECT id, name, description, sport_type, age_group, price_per_hour, is_active
		FROM equipment_sets
		WHERE id = $1
	`, id).Scan(&set.ID, &set.Name, &set.Description, &set.SportType, &set.AgeGroup, &set.PricePerHour, &set.IsActive)
	if err != nil {
		return nil, fmt.Errorf("load created equipment set: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT esi.equipment_category_id, ec.name, esi.quantity
		FROM equipment_set_items esi
		JOIN equipment_categories ec ON ec.id = esi.equipment_category_id
		WHERE esi.equipment_set_id = $1
		ORDER BY esi.equipment_category_id
	`, id)
	if err != nil {
		return nil, fmt.Errorf("load created set items: %w", err)
	}

	set.Items = make([]EquipmentSetItem, 0)
	for rows.Next() {
		var item EquipmentSetItem
		if err := rows.Scan(&item.CategoryID, &item.CategoryName, &item.Quantity); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan created set item: %w", err)
		}
		set.Items = append(set.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("read created set items: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create equipment set: %w", err)
	}

	return &set, nil
}

func (r *PostgresRepository) UpdateEquipmentSet(ctx context.Context, id int, params UpdateEquipmentSetParams) (*EquipmentSet, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin update equipment set: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(82416310)"); err != nil {
		return nil, err
	}
	var sportType string
	err = tx.QueryRow(ctx, "SELECT sport_type FROM equipment_sets WHERE id = $1 FOR UPDATE", id).Scan(&sportType)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	itemsChanged := false
	if params.Items != nil {
		categoryIDs := make([]int, 0, len(*params.Items))
		quantities := make([]int, 0, len(*params.Items))
		for _, item := range *params.Items {
			categoryIDs = append(categoryIDs, item.CategoryID)
			quantities = append(quantities, item.Quantity)
		}
		query := `SELECT EXISTS (
			SELECT 1 FROM (SELECT equipment_category_id, quantity FROM equipment_set_items WHERE equipment_set_id = $1) stored
			FULL JOIN unnest($2::int[], $3::int[]) requested(category_id, quantity)
			  ON requested.category_id = stored.equipment_category_id
			WHERE stored.quantity IS DISTINCT FROM requested.quantity
		)`
		if err := tx.QueryRow(ctx, query, id, categoryIDs, quantities).Scan(&itemsChanged); err != nil {
			return nil, err
		}
	}
	if itemsChanged || (params.SportType != nil && *params.SportType != sportType) {
		var reserved bool
		query := `SELECT EXISTS (
			SELECT 1 FROM booked_equipment_sets s JOIN equipment_bookings b ON b.id = s.booking_id
			WHERE s.equipment_set_id = $1 AND ` + activeEquipmentBookingCondition + `
		)`
		if err := tx.QueryRow(ctx, query, id).Scan(&reserved); err != nil {
			return nil, err
		}
		if reserved {
			return nil, ErrConflict
		}
	}

	query := `
		UPDATE equipment_sets
		SET name = COALESCE($2, name),
			description = COALESCE($3, description),
			sport_type = COALESCE($4, sport_type),
			age_group = COALESCE($5, age_group),
			price_per_hour = COALESCE($6, price_per_hour),
			is_active = COALESCE($7, is_active)
		WHERE id = $1
		RETURNING id
	`

	var updatedID int
	err = tx.QueryRow(ctx, query, id, params.Name, params.Description, params.SportType, params.AgeGroup, params.PricePerHour, params.IsActive).Scan(&updatedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update equipment set: %w", dbError(err))
	}

	if itemsChanged {
		_, err = tx.Exec(ctx, "DELETE FROM equipment_set_items WHERE equipment_set_id = $1", id)
		if err != nil {
			return nil, fmt.Errorf("delete old equipment set items: %w", dbError(err))
		}

		for _, item := range *params.Items {
			_, err = tx.Exec(ctx, `
				INSERT INTO equipment_set_items (equipment_set_id, equipment_category_id, quantity)
				VALUES ($1, $2, $3)
			`, id, item.CategoryID, item.Quantity)
			if err != nil {
				return nil, fmt.Errorf("replace equipment set item: %w", dbError(err))
			}
		}
	}

	var set EquipmentSet
	err = tx.QueryRow(ctx, `
		SELECT id, name, description, sport_type, age_group, price_per_hour, is_active
		FROM equipment_sets
		WHERE id = $1
	`, updatedID).Scan(&set.ID, &set.Name, &set.Description, &set.SportType, &set.AgeGroup, &set.PricePerHour, &set.IsActive)
	if err != nil {
		return nil, fmt.Errorf("load updated equipment set: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT esi.equipment_category_id, ec.name, esi.quantity
		FROM equipment_set_items esi
		JOIN equipment_categories ec ON ec.id = esi.equipment_category_id
		WHERE esi.equipment_set_id = $1
		ORDER BY esi.equipment_category_id
	`, updatedID)
	if err != nil {
		return nil, fmt.Errorf("load updated set items: %w", err)
	}

	set.Items = make([]EquipmentSetItem, 0)
	for rows.Next() {
		var item EquipmentSetItem
		if err := rows.Scan(&item.CategoryID, &item.CategoryName, &item.Quantity); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan updated set item: %w", err)
		}
		set.Items = append(set.Items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("read updated set items: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit update equipment set: %w", err)
	}

	return &set, nil
}

func (r *PostgresRepository) DeleteEquipmentSet(ctx context.Context, id int) error {
	query := `UPDATE equipment_sets SET is_active = false WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deactivate equipment set: %w", dbError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
