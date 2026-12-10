package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// INSTRUCTOR SCHEDULES

func (r *PostgresRepository) GetInstructorSchedules(ctx context.Context, instructorID int, filter ScheduleFilter) ([]InstructorSchedule, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM instructors WHERE id = $1)", instructorID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("check instructor: %w", err)
	}
	if !exists {
		return nil, ErrNotFound
	}

	query := `
		SELECT id, starts_at, ends_at
		FROM instructor_schedules
		WHERE instructor_id = $1
		  AND ($2::date IS NULL OR (ends_at AT TIME ZONE 'Europe/Moscow')::date >= $2::date)
		  AND ($3::date IS NULL OR (starts_at AT TIME ZONE 'Europe/Moscow')::date <= $3::date)
		ORDER BY starts_at, id
	`

	rows, err := r.pool.Query(ctx, query, instructorID, filter.DateFrom, filter.DateTo)
	if err != nil {
		return nil, fmt.Errorf("get instructor schedules: %w", err)
	}
	defer rows.Close()

	schedules := make([]InstructorSchedule, 0)
	for rows.Next() {
		var schedule InstructorSchedule
		err := rows.Scan(&schedule.ID, &schedule.StartsAt, &schedule.EndsAt)
		if err != nil {
			return nil, fmt.Errorf("scan instructor schedule: %w", err)
		}
		schedules = append(schedules, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read instructor schedules: %w", err)
	}

	return schedules, nil
}

func (r *PostgresRepository) CreateInstructorSchedule(ctx context.Context, instructorID int, params CreateScheduleParams) (*InstructorSchedule, error) {
	query := `
		INSERT INTO instructor_schedules (instructor_id, starts_at, ends_at)
		VALUES ($1, $2, $3)
		RETURNING id, starts_at, ends_at
	`

	var schedule InstructorSchedule
	err := r.pool.QueryRow(ctx, query, instructorID, params.StartsAt, params.EndsAt).Scan(&schedule.ID, &schedule.StartsAt, &schedule.EndsAt)
	if err != nil {
		return nil, fmt.Errorf("create instructor schedule: %w", dbError(err))
	}

	return &schedule, nil
}

func (r *PostgresRepository) UpdateInstructorSchedule(ctx context.Context, instructorID, scheduleID int, params UpdateScheduleParams) (*InstructorSchedule, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(82416311)"); err != nil {
		return nil, err
	}

	query := `
		UPDATE instructor_schedules s
		SET starts_at = COALESCE($3, s.starts_at),
			ends_at = COALESCE($4, s.ends_at)
		WHERE s.id = $1
		  AND s.instructor_id = $2
		  AND NOT EXISTS (
			  SELECT 1
			  FROM lesson_bookings lb
			  WHERE lb.instructor_id = s.instructor_id
			    AND lb.status = 'confirmed'
			    AND lb.starts_at >= s.starts_at
			    AND lb.ends_at <= s.ends_at
			    AND (
			        lb.starts_at < COALESCE($3, s.starts_at)
			        OR lb.ends_at > COALESCE($4, s.ends_at)
			    )
		  )
		AND NOT EXISTS (
		  SELECT 1 FROM instructor_time_off t
		  WHERE t.instructor_id = s.instructor_id AND t.starts_at >= s.starts_at AND t.ends_at <= s.ends_at
		  AND (t.starts_at < COALESCE($3, s.starts_at) OR t.ends_at > COALESCE($4, s.ends_at))
	  )
		RETURNING s.id, s.starts_at, s.ends_at
	`

	var schedule InstructorSchedule
	err = tx.QueryRow(ctx, query, scheduleID, instructorID, params.StartsAt, params.EndsAt).Scan(&schedule.ID, &schedule.StartsAt, &schedule.EndsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		checkErr := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM instructor_schedules WHERE id = $1 AND instructor_id = $2)", scheduleID, instructorID).Scan(&exists)
		if checkErr != nil {
			return nil, fmt.Errorf("check instructor schedule: %w", checkErr)
		}
		if exists {
			return nil, ErrConflict
		}
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update instructor schedule: %w", dbError(err))
	}

	return &schedule, tx.Commit(ctx)
}

func (r *PostgresRepository) DeleteInstructorSchedule(ctx context.Context, instructorID, scheduleID int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(82416311)"); err != nil {
		return err
	}

	query := `
		DELETE FROM instructor_schedules s
		WHERE s.id = $1
		  AND s.instructor_id = $2
		  AND NOT EXISTS (
			  SELECT 1
			  FROM lesson_bookings lb
			  WHERE lb.instructor_id = s.instructor_id
			    AND lb.status = 'confirmed'
			    AND lb.starts_at >= s.starts_at
			    AND lb.ends_at <= s.ends_at
		  )
	  AND NOT EXISTS (
		  SELECT 1 FROM instructor_time_off t
		  WHERE t.instructor_id = s.instructor_id AND t.starts_at >= s.starts_at AND t.ends_at <= s.ends_at
	  )
	`

	tag, err := tx.Exec(ctx, query, scheduleID, instructorID)
	if err != nil {
		return fmt.Errorf("delete instructor schedule: %w", dbError(err))
	}
	if tag.RowsAffected() > 0 {
		return tx.Commit(ctx)
	}

	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM instructor_schedules WHERE id = $1 AND instructor_id = $2)", scheduleID, instructorID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check instructor schedule: %w", err)
	}
	if exists {
		return ErrConflict
	}

	return ErrNotFound
}
