package admin

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// LESSON BOOKINGS

const lessonBookingSelect = `
	SELECT lb.id, lb.user_id, client.name, lb.instructor_id,
	       instructor_user.name, lb.service_id, s.name,
	       lb.starts_at, lb.ends_at, lb.status, lb.total_price, lb.created_at
	FROM lesson_bookings lb
	JOIN users client ON client.id = lb.user_id
	JOIN instructors i ON i.id = lb.instructor_id
	JOIN users instructor_user ON instructor_user.id = i.user_id
	JOIN services s ON s.id = lb.service_id
`

func (r *PostgresRepository) GetLessonBookingByID(ctx context.Context, id int) (*AdminLessonBooking, error) {
	query := lessonBookingSelect + " WHERE lb.id = $1"

	var booking AdminLessonBooking
	err := r.pool.QueryRow(ctx, query, id).Scan(&booking.ID, &booking.UserID, &booking.ClientName, &booking.InstructorID, &booking.InstructorName, &booking.ServiceID, &booking.ServiceName, &booking.StartsAt, &booking.EndsAt, &booking.Status, &booking.TotalPrice, &booking.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get lesson booking: %w", err)
	}

	return &booking, nil
}

func (r *PostgresRepository) GetLessonBookings(ctx context.Context, filter LessonBookingFilter) ([]AdminLessonBooking, error) {
	query := lessonBookingSelect + `
		WHERE ($1::text IS NULL OR lb.status = $1)
		  AND ($2::date IS NULL OR (lb.starts_at AT TIME ZONE 'Europe/Moscow')::date = $2::date)
		  AND ($3::integer IS NULL OR lb.user_id = $3)
		  AND ($4::integer IS NULL OR lb.instructor_id = $4)
		ORDER BY lb.starts_at DESC, lb.id DESC
	`

	rows, err := r.pool.Query(ctx, query, filter.Status, filter.Date, filter.UserID, filter.InstructorID)
	if err != nil {
		return nil, fmt.Errorf("get lesson bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]AdminLessonBooking, 0)
	for rows.Next() {
		var booking AdminLessonBooking
		err := rows.Scan(&booking.ID, &booking.UserID, &booking.ClientName, &booking.InstructorID, &booking.InstructorName, &booking.ServiceID, &booking.ServiceName, &booking.StartsAt, &booking.EndsAt, &booking.Status, &booking.TotalPrice, &booking.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan lesson booking: %w", err)
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read lesson bookings: %w", err)
	}

	return bookings, nil
}

func (r *PostgresRepository) UpdateLessonBookingStatus(ctx context.Context, id int, status string) (*AdminLessonBooking, error) {
	query := `
		UPDATE lesson_bookings
		SET status = $2
		WHERE id = $1
		  AND status = 'confirmed'
		  AND (
			  ($2 = 'cancelled' AND starts_at > NOW())
			  OR ($2 = 'completed' AND ends_at <= NOW())
			  OR ($2 = 'no_show' AND starts_at <= NOW())
		  )
		RETURNING id
	`

	var updatedID int
	err := r.pool.QueryRow(ctx, query, id, status).Scan(&updatedID)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		checkErr := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM lesson_bookings WHERE id = $1)", id).Scan(&exists)
		if checkErr != nil {
			return nil, fmt.Errorf("check lesson booking: %w", checkErr)
		}
		if exists {
			return nil, ErrInvalidTransition
		}
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update lesson booking status: %w", dbError(err))
	}

	return r.GetLessonBookingByID(ctx, updatedID)
}

// INSTRUCTOR BOOKING STATUS

func (r *PostgresRepository) UpdateOwnLessonBookingStatus(ctx context.Context, userID, bookingID int, status string) (*InstructorBooking, error) {
	query := `
		UPDATE lesson_bookings lb
		SET status = $3
		FROM instructors i
		WHERE lb.id = $2
		  AND i.id = lb.instructor_id
		  AND i.user_id = $1
		  AND lb.status = 'confirmed'
		  AND (
			  ($3 = 'completed' AND lb.ends_at <= NOW())
			  OR ($3 = 'no_show' AND lb.starts_at <= NOW())
		  )
		RETURNING lb.id
	`

	var id int
	err := r.pool.QueryRow(ctx, query, userID, bookingID, status).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		checkErr := r.pool.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1
				FROM lesson_bookings lb
				JOIN instructors i ON i.id = lb.instructor_id
				WHERE lb.id = $1 AND i.user_id = $2
			)
		`, bookingID, userID).Scan(&exists)
		if checkErr != nil {
			return nil, fmt.Errorf("check instructor booking: %w", checkErr)
		}
		if exists {
			return nil, ErrInvalidTransition
		}
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update instructor booking status: %w", dbError(err))
	}

	query = `
		SELECT lb.id, u.name, s.name, lb.starts_at, lb.ends_at, lb.status
		FROM lesson_bookings lb
		JOIN users u ON u.id = lb.user_id
		JOIN services s ON s.id = lb.service_id
		WHERE lb.id = $1
	`

	var booking InstructorBooking
	err = r.pool.QueryRow(ctx, query, id).Scan(&booking.ID, &booking.ClientName, &booking.ServiceName, &booking.StartsAt, &booking.EndsAt, &booking.Status)
	if err != nil {
		return nil, fmt.Errorf("load instructor booking: %w", err)
	}

	return &booking, nil
}
