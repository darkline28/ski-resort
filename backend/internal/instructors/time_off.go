package instructors

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrInvalidTimeOff = errors.New("invalid time off")
var ErrTimeOffNotFound = errors.New("time off not found")
var ErrTimeOffConflict = errors.New("time off conflicts with schedule or another reservation")

type TimeOff struct {
	ID       int
	StartsAt time.Time
	EndsAt   time.Time
	Reason   *string
}

func (s *InstructorService) GetTimeOff(ctx context.Context, userID int) ([]TimeOff, error) {
	return s.repo.GetTimeOff(ctx, userID)
}

func (s *InstructorService) SaveTimeOff(ctx context.Context, userID, id int, block TimeOff) (TimeOff, error) {
	if id < 0 || !block.StartsAt.After(time.Now()) || !block.EndsAt.After(block.StartsAt) {
		return TimeOff{}, ErrInvalidTimeOff
	}
	if block.Reason != nil {
		reason := strings.TrimSpace(*block.Reason)
		if utf8.RuneCountInString(reason) > 500 || strings.ContainsRune(reason, 0) {
			return TimeOff{}, ErrInvalidTimeOff
		}
		block.Reason = &reason
	}
	instructorID, err := s.repo.GetInstructorByUserID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return TimeOff{}, ErrInstructorNotFound
	}
	if err != nil {
		return TimeOff{}, err
	}
	return s.repo.SaveTimeOff(ctx, instructorID, id, block)
}

func (s *InstructorService) DeleteTimeOff(ctx context.Context, userID, id int) error {
	if id <= 0 {
		return ErrInvalidTimeOff
	}
	return s.repo.DeleteTimeOff(ctx, userID, id)
}

func (r *PostgresRepository) GetTimeOff(ctx context.Context, userID int) ([]TimeOff, error) {
	query := `
		SELECT t.id, t.starts_at, t.ends_at, t.reason
		FROM instructor_time_off t JOIN instructors i ON i.id = t.instructor_id
		WHERE i.user_id = $1 ORDER BY t.starts_at, t.id`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]TimeOff, 0)
	for rows.Next() {
		var block TimeOff
		if err := rows.Scan(&block.ID, &block.StartsAt, &block.EndsAt, &block.Reason); err != nil {
			return nil, err
		}
		result = append(result, block)
	}
	return result, rows.Err()
}

func (r *PostgresRepository) SaveTimeOff(ctx context.Context, instructorID, id int, block TimeOff) (TimeOff, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TimeOff{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(82416311)"); err != nil {
		return TimeOff{}, err
	}
	if id > 0 {
		var start time.Time
		err := tx.QueryRow(ctx, "SELECT starts_at FROM instructor_time_off WHERE id = $1 AND instructor_id = $2 FOR UPDATE", id, instructorID).Scan(&start)
		if errors.Is(err, pgx.ErrNoRows) {
			return TimeOff{}, ErrTimeOffNotFound
		}
		if err != nil {
			return TimeOff{}, err
		}
		if !start.After(time.Now()) {
			return TimeOff{}, ErrInvalidTimeOff
		}
	}
	var allowed bool
	query := `SELECT $2::timestamptz > statement_timestamp()
		AND EXISTS (SELECT 1 FROM instructor_schedules WHERE instructor_id = $1 AND starts_at <= $2 AND ends_at >= $3)
		AND NOT EXISTS (SELECT 1 FROM lesson_bookings WHERE instructor_id = $1 AND status = 'confirmed' AND starts_at < $3 AND ends_at > $2)`
	if err := tx.QueryRow(ctx, query, instructorID, block.StartsAt, block.EndsAt).Scan(&allowed); err != nil {
		return TimeOff{}, err
	}
	if !allowed {
		return TimeOff{}, ErrTimeOffConflict
	}
	if id == 0 {
		err = tx.QueryRow(ctx, "INSERT INTO instructor_time_off (instructor_id, starts_at, ends_at, reason) VALUES ($1, $2, $3, $4) RETURNING id, starts_at, ends_at", instructorID, block.StartsAt, block.EndsAt, block.Reason).Scan(&block.ID, &block.StartsAt, &block.EndsAt)
	} else {
		err = tx.QueryRow(ctx, "UPDATE instructor_time_off SET starts_at = $3, ends_at = $4, reason = $5 WHERE id = $1 AND instructor_id = $2 RETURNING id, starts_at, ends_at", id, instructorID, block.StartsAt, block.EndsAt, block.Reason).Scan(&block.ID, &block.StartsAt, &block.EndsAt)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "instructor_time_off_no_overlap" {
		return TimeOff{}, ErrTimeOffConflict
	}
	if err != nil {
		return TimeOff{}, err
	}
	return block, tx.Commit(ctx)
}

func (r *PostgresRepository) DeleteTimeOff(ctx context.Context, userID, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM instructor_time_off t USING instructors i WHERE t.id = $1 AND t.instructor_id = i.id AND i.user_id = $2", id, userID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrTimeOffNotFound
	}
	return err
}
