package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgconn"
)

// EQUIPMENT

func (r *PostgresRepository) GetEquipmentByID(ctx context.Context, id int) (*Equipment, error) {
	query := `SELECT id, category_id, name, description, image_url, price_per_hour, sport_type FROM equipment WHERE id = $1`
	var equipment Equipment
	err := r.pool.QueryRow(ctx, query, id).Scan(&equipment.ID, &equipment.CategoryID, &equipment.Name, &equipment.Description, &equipment.ImageURL, &equipment.PricePerHour, &equipment.SportType)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get equipment: %w", dbError(err))
	}
	return &equipment, nil
}

func (r *PostgresRepository) GetEquipmentCategoryCode(ctx context.Context, id int) (string, error) {
	var code string
	err := r.pool.QueryRow(ctx, `SELECT code FROM equipment_categories WHERE id = $1`, id).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidReference
	}
	if err != nil {
		return "", fmt.Errorf("get equipment category: %w", dbError(err))
	}
	return code, nil
}

func (r *PostgresRepository) CreateEquipment(ctx context.Context, params CreateEquipmentParams) (*Equipment, error) {
	query := `
		INSERT INTO equipment (category_id, name, description, image_url, price_per_hour, sport_type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, category_id, name, description, image_url, price_per_hour, sport_type
	`

	var equipment Equipment
	err := r.pool.QueryRow(ctx, query, params.CategoryID, params.Name, params.Description, params.ImageURL, params.PricePerHour, params.SportType).Scan(&equipment.ID, &equipment.CategoryID, &equipment.Name, &equipment.Description, &equipment.ImageURL, &equipment.PricePerHour, &equipment.SportType)
	if err != nil {
		return nil, fmt.Errorf("create equipment: %w", dbError(err))
	}

	return &equipment, nil
}

func (r *PostgresRepository) UpdateEquipment(ctx context.Context, id int, params UpdateEquipmentParams) (*Equipment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(82416310)"); err != nil {
		return nil, err
	}
	var categoryID int
	var sportType string
	err = tx.QueryRow(ctx, "SELECT category_id, sport_type FROM equipment WHERE id = $1 FOR UPDATE", id).Scan(&categoryID, &sportType)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if (params.CategoryID != nil && *params.CategoryID != categoryID) || (params.SportType != nil && *params.SportType != sportType) {
		var reserved bool
		query := `SELECT EXISTS (
			SELECT 1 FROM equipment_units u
			JOIN equipment_booking_items i ON i.equipment_unit_id = u.id
			JOIN equipment_bookings b ON b.id = i.booking_id
			WHERE u.equipment_id = $1 AND ` + activeEquipmentBookingCondition + `
		)`
		if err := tx.QueryRow(ctx, query, id).Scan(&reserved); err != nil {
			return nil, err
		}
		if reserved {
			return nil, ErrConflict
		}
	}

	query := `
		UPDATE equipment
		SET category_id = COALESCE($2, category_id),
			name = COALESCE($3, name),
			description = COALESCE($4, description),
			image_url = COALESCE($5, image_url),
			price_per_hour = COALESCE($6, price_per_hour),
            sport_type = COALESCE($7, sport_type)
		WHERE id = $1
		RETURNING id, category_id, name, description, image_url, price_per_hour, sport_type
	`

	var equipment Equipment
	err = tx.QueryRow(ctx, query, id, params.CategoryID, params.Name, params.Description, params.ImageURL, params.PricePerHour, params.SportType).Scan(&equipment.ID, &equipment.CategoryID, &equipment.Name, &equipment.Description, &equipment.ImageURL, &equipment.PricePerHour, &equipment.SportType)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update equipment: %w", dbError(err))
	}

	return &equipment, tx.Commit(ctx)
}

func (r *PostgresRepository) DeleteEquipment(ctx context.Context, id int) error {
	query := `DELETE FROM equipment WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrConflict
		}
		return fmt.Errorf("delete equipment: %w", dbError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
