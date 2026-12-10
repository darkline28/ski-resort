package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// INSTRUCTORS

func (r *PostgresRepository) GetInstructorByID(ctx context.Context, id int) (*Instructor, error) {
	query := `
		SELECT i.id, u.name, i.specialization, i.description, i.experience_years, i.image_url, i.is_active
		FROM instructors i
		JOIN users u ON u.id = i.user_id
		WHERE i.id = $1
	`

	var instructor Instructor
	err := r.pool.QueryRow(ctx, query, id).Scan(&instructor.ID, &instructor.Name, &instructor.Specialization, &instructor.Description, &instructor.ExperienceYears, &instructor.ImageURL, &instructor.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get instructor: %w", err)
	}

	return &instructor, nil
}

func (r *PostgresRepository) GetInstructors(ctx context.Context) ([]Instructor, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id
		FROM instructors
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("get instructor ids: %w", err)
	}

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan instructor id: %w", err)
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("read instructor ids: %w", err)
	}

	instructors := make([]Instructor, 0, len(ids))
	for _, id := range ids {
		instructor, err := r.GetInstructorByID(ctx, id)
		if err != nil {
			return nil, err
		}
		instructors = append(instructors, *instructor)
	}

	return instructors, nil
}

func (r *PostgresRepository) CreateInstructor(ctx context.Context, params CreateInstructorParams) (*Instructor, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID int
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET role = 'instructor'
		WHERE id = $1 AND role IN ('client', 'instructor')
		RETURNING id
	`, params.UserID).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidReference
	}
	if err != nil {
		return nil, fmt.Errorf("assign instructor role: %w", dbError(err))
	}

	var instructorID int
	err = tx.QueryRow(ctx, `
		INSERT INTO instructors (
			user_id, specialization, description,
			experience_years, image_url, is_active
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, userID, params.Specialization, params.Description,
		params.ExperienceYears, params.ImageURL, params.IsActive,
	).Scan(&instructorID)

	if err != nil {
		return nil, fmt.Errorf("create instructor: %w", dbError(err))
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit instructor creation: %w", err)
	}

	return r.GetInstructorByID(ctx, instructorID)
}

func (r *PostgresRepository) UpdateInstructor(ctx context.Context, id int, params UpdateInstructorParams) (*Instructor, error) {
	query := `
		UPDATE instructors
		SET specialization = COALESCE($2, specialization),
			description = COALESCE($3, description),
			experience_years = COALESCE($4, experience_years),
			image_url = COALESCE($5, image_url),
			is_active = COALESCE($6, is_active)
		WHERE id = $1
		RETURNING id
	`

	var updatedID int
	err := r.pool.QueryRow(ctx, query, id, params.Specialization, params.Description, params.ExperienceYears, params.ImageURL, params.IsActive).Scan(&updatedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update instructor: %w", dbError(err))
	}

	return r.GetInstructorByID(ctx, updatedID)
}

func (r *PostgresRepository) DeleteInstructor(ctx context.Context, id int) error {
	query := `UPDATE instructors SET is_active = false WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deactivate instructor: %w", dbError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// INSTRUCTOR SERVICES

func (r *PostgresRepository) GetInstructorServices(ctx context.Context, instructorID int) ([]ServiceModel, error) {
	if _, err := r.GetInstructorByID(ctx, instructorID); err != nil {
		return nil, err
	}

	query := `
		SELECT s.id, s.name, s.description, s.duration_minutes, s.price, s.is_active
		FROM instructor_services ins
		JOIN services s ON s.id = ins.service_id
		WHERE ins.instructor_id = $1
		ORDER BY s.id
	`

	rows, err := r.pool.Query(ctx, query, instructorID)
	if err != nil {
		return nil, fmt.Errorf("get instructor services: %w", err)
	}
	defer rows.Close()

	services := make([]ServiceModel, 0)
	for rows.Next() {
		var service ServiceModel
		if err := rows.Scan(&service.ID, &service.Name, &service.Description, &service.DurationMinutes, &service.Price, &service.IsActive); err != nil {
			return nil, fmt.Errorf("scan instructor service: %w", err)
		}
		services = append(services, service)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read instructor services: %w", err)
	}

	return services, nil
}

func (r *PostgresRepository) AssignInstructorService(ctx context.Context, instructorID, serviceID int) error {
	query := `
		INSERT INTO instructor_services (instructor_id, service_id)
		SELECT i.id, s.id
		FROM instructors i CROSS JOIN services s
		WHERE i.id = $1 AND s.id = $2
		RETURNING instructor_id
	`

	var id int
	err := r.pool.QueryRow(ctx, query, instructorID, serviceID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("assign instructor service: %w", dbError(err))
	}

	return nil
}

func (r *PostgresRepository) RemoveInstructorService(ctx context.Context, instructorID, serviceID int) error {
	query := `DELETE FROM instructor_services WHERE instructor_id = $1 AND service_id = $2`

	tag, err := r.pool.Exec(ctx, query, instructorID, serviceID)
	if err != nil {
		return fmt.Errorf("remove instructor service: %w", dbError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
