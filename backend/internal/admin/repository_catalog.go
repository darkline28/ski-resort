package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// CLIENTS

func (r *PostgresRepository) GetClients(ctx context.Context) ([]Client, error) {
	query := `SELECT id, name, email, phone FROM users WHERE role = 'client' ORDER BY id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get clients: %w", err)
	}
	defer rows.Close()

	clients := make([]Client, 0)
	for rows.Next() {
		var client Client
		if err := rows.Scan(&client.ID, &client.Name, &client.Email, &client.Phone); err != nil {
			return nil, fmt.Errorf("scan client: %w", err)
		}
		clients = append(clients, client)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read clients: %w", err)
	}

	return clients, nil
}

// SERVICES

func (r *PostgresRepository) GetServices(ctx context.Context) ([]ServiceModel, error) {
	query := `SELECT id, name, description, duration_minutes, price, is_active FROM services ORDER BY id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get services: %w", err)
	}
	defer rows.Close()

	services := make([]ServiceModel, 0)
	for rows.Next() {
		var service ServiceModel
		if err := rows.Scan(&service.ID, &service.Name, &service.Description, &service.DurationMinutes, &service.Price, &service.IsActive); err != nil {
			return nil, fmt.Errorf("scan service: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read services: %w", err)
	}

	return services, nil
}

func (r *PostgresRepository) GetServiceByID(ctx context.Context, id int) (*ServiceModel, error) {
	query := `SELECT id, name, description, duration_minutes, price, is_active FROM services WHERE id = $1`

	var service ServiceModel
	err := r.pool.QueryRow(ctx, query, id).Scan(&service.ID, &service.Name, &service.Description, &service.DurationMinutes, &service.Price, &service.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get service: %w", err)
	}

	return &service, nil
}

func (r *PostgresRepository) CreateService(ctx context.Context, params CreateServiceParams) (*ServiceModel, error) {
	query := `
		INSERT INTO services (name, description, duration_minutes, price, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, description, duration_minutes, price, is_active
	`

	var service ServiceModel
	err := r.pool.QueryRow(ctx, query, params.Name, params.Description, params.DurationMinutes, params.Price, params.IsActive).Scan(&service.ID, &service.Name, &service.Description, &service.DurationMinutes, &service.Price, &service.IsActive)
	if err != nil {
		return nil, fmt.Errorf("create service: %w", dbError(err))
	}

	return &service, nil
}

func (r *PostgresRepository) UpdateService(ctx context.Context, id int, params UpdateServiceParams) (*ServiceModel, error) {
	query := `
		UPDATE services
		SET name = COALESCE($2, name),
			description = COALESCE($3, description),
			duration_minutes = COALESCE($4, duration_minutes),
			price = COALESCE($5, price),
			is_active = COALESCE($6, is_active)
		WHERE id = $1
		RETURNING id, name, description, duration_minutes, price, is_active
	`

	var service ServiceModel
	err := r.pool.QueryRow(ctx, query, id, params.Name, params.Description, params.DurationMinutes, params.Price, params.IsActive).Scan(&service.ID, &service.Name, &service.Description, &service.DurationMinutes, &service.Price, &service.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update service: %w", dbError(err))
	}

	return &service, nil
}

func (r *PostgresRepository) DeleteService(ctx context.Context, id int) error {
	query := `UPDATE services SET is_active = false WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deactivate service: %w", dbError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
