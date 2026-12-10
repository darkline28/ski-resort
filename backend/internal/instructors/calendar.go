package instructors

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidCalendarRange = errors.New("invalid calendar range")

type Calendar struct {
	Schedules []InstructorSchedule
	TimeOff   []TimeOff
	Bookings  []InstructorBooking
	Free      []AvailableSlot
}

func calendarRange(from, to time.Time) (time.Time, time.Time, error) {
	if from.IsZero() || to.Before(from) || to.After(from.AddDate(0, 0, 365)) {
		return time.Time{}, time.Time{}, ErrInvalidCalendarRange
	}
	location, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, location)
	end := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, location).AddDate(0, 0, 1)
	return start, end, nil
}

func (s *InstructorService) GetCalendar(ctx context.Context, userID int, from, to time.Time) (Calendar, error) {
	start, end, err := calendarRange(from, to)
	if err != nil {
		return Calendar{}, err
	}
	id, err := s.repo.GetInstructorByUserID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Calendar{}, ErrInstructorNotFound
	}
	if err != nil {
		return Calendar{}, err
	}
	calendar, err := s.repo.GetCalendar(ctx, id, start, end)
	if err != nil {
		return Calendar{}, err
	}
	busy := make([]BookedInterval, 0, len(calendar.Bookings))
	for _, booking := range calendar.Bookings {
		if booking.Status != "cancelled" {
			busy = append(busy, BookedInterval{StartsAt: booking.StartsAt, EndsAt: booking.EndsAt})
		}
	}
	for _, block := range calendar.TimeOff {
		busy = append(busy, BookedInterval{StartsAt: block.StartsAt, EndsAt: block.EndsAt})
	}
	sort.Slice(busy, func(i, j int) bool { return busy[i].StartsAt.Before(busy[j].StartsAt) })
	calendar.Free = calendarFree(calendar.Schedules, busy)
	return calendar, nil
}

func calendarFree(schedules []InstructorSchedule, busy []BookedInterval) []AvailableSlot {
	free := make([]AvailableSlot, 0)
	for _, schedule := range schedules {
		cursor := schedule.StartsAt
		for _, interval := range busy {
			if !interval.StartsAt.Before(schedule.EndsAt) {
				break
			}
			if !interval.EndsAt.After(cursor) {
				continue
			}
			if cursor.Before(interval.StartsAt) {
				free = append(free, AvailableSlot{StartsAt: cursor, EndsAt: interval.StartsAt})
			}
			cursor = interval.EndsAt
		}
		if cursor.Before(schedule.EndsAt) {
			free = append(free, AvailableSlot{StartsAt: cursor, EndsAt: schedule.EndsAt})
		}
	}
	return free
}

func (r *PostgresRepository) GetCalendar(ctx context.Context, instructorID int, start, end time.Time) (Calendar, error) {
	query := `
		SELECT 'schedule' AS kind, id, greatest(starts_at, $2) AS starts_at, least(ends_at, $3),
		       '' AS client_name, '' AS service_name, '' AS status, NULL::text AS reason
		FROM instructor_schedules
		WHERE instructor_id = $1 AND starts_at < $3 AND ends_at > $2
		UNION ALL
		SELECT 'booking', b.id, b.starts_at, b.ends_at, u.name, s.name, b.status, NULL::text
		FROM lesson_bookings b
		JOIN users u ON u.id = b.user_id
		JOIN services s ON s.id = b.service_id
		WHERE b.instructor_id = $1 AND b.starts_at < $3 AND b.ends_at > $2
		UNION ALL
		SELECT 'time_off', id, starts_at, ends_at, '', '', '', reason FROM instructor_time_off
		WHERE instructor_id = $1 AND starts_at < $3 AND ends_at > $2
		ORDER BY starts_at, id
	`
	rows, err := r.pool.Query(ctx, query, instructorID, start, end)
	if err != nil {
		return Calendar{}, err
	}
	defer rows.Close()

	result := Calendar{Schedules: []InstructorSchedule{}, Bookings: []InstructorBooking{}, TimeOff: []TimeOff{}}
	for rows.Next() {
		var kind string
		var b InstructorBooking
		var reason *string
		if err := rows.Scan(&kind, &b.ID, &b.StartsAt, &b.EndsAt, &b.ClientName, &b.ServiceName, &b.Status, &reason); err != nil {
			return Calendar{}, err
		}
		if kind == "schedule" {
			result.Schedules = append(result.Schedules, InstructorSchedule{ID: b.ID, StartsAt: b.StartsAt, EndsAt: b.EndsAt})
		} else if kind == "time_off" {
			result.TimeOff = append(result.TimeOff, TimeOff{ID: b.ID, StartsAt: b.StartsAt, EndsAt: b.EndsAt, Reason: reason})
		} else {
			result.Bookings = append(result.Bookings, b)
		}
	}
	return result, rows.Err()
}
