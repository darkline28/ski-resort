package bookings

import (
	"context"
	"time"
)

type BookingSummary struct {
	ID         int
	Kind       string
	Title      string
	Status     string
	StartsAt   time.Time
	EndsAt     time.Time
	IssuedAt   *time.Time
	ReturnedAt *time.Time
	TotalPrice int
}

func (s *Service) GetMyBookingTimeline(ctx context.Context, userID int, view string, limit, offset int) ([]BookingSummary, error) {
	if userID <= 0 || (view != "upcoming" && view != "history" && view != "active") || limit < 1 || limit > 100 || offset < 0 {
		return nil, ErrInvalidBookingInput
	}
	return s.repo.GetMyBookingTimeline(ctx, userID, view, limit, offset)
}

func (r *PostgresRepository) GetMyBookingTimeline(ctx context.Context, userID int, view string, limit, offset int) ([]BookingSummary, error) {
	query := `
		WITH all_bookings AS (
			SELECT b.id, 'lesson' AS kind, s.name AS title, b.status, b.starts_at, b.ends_at,
			       NULL::timestamptz AS issued_at, NULL::timestamptz AS returned_at, b.total_price
			FROM lesson_bookings b JOIN services s ON s.id = b.service_id WHERE b.user_id = $1
			UNION ALL
			SELECT id, 'equipment', '', status, starts_at, ends_at, issued_at, returned_at, total_price
			FROM equipment_bookings WHERE user_id = $1
		), page AS (
			SELECT * FROM all_bookings
			WHERE ($2 = 'upcoming' AND status IN ('pending', 'confirmed') AND starts_at > NOW())
			   OR ($2 = 'active' AND (status = 'issued' OR
			       (kind = 'lesson' AND status = 'confirmed' AND starts_at <= NOW() AND ends_at > NOW())))
			   OR ($2 = 'history' AND (status IN ('cancelled', 'completed', 'no_show', 'returned') OR
			       (status IN ('pending', 'confirmed') AND ends_at <= NOW())))
			ORDER BY CASE WHEN $2 = 'history' THEN starts_at END DESC,
			         CASE WHEN $2 <> 'history' THEN starts_at END ASC, kind, id
			LIMIT $3 OFFSET $4
		)
		SELECT p.id, p.kind,
		       CASE WHEN p.kind = 'lesson' THEN p.title ELSE COALESCE(names.title, 'Аренда снаряжения') END,
		       p.status, p.starts_at, p.ends_at, p.issued_at, p.returned_at, p.total_price
		FROM page p
		LEFT JOIN LATERAL (
			SELECT string_agg(DISTINCT e.name, ', ' ORDER BY e.name) AS title
			FROM equipment_booking_items i
			JOIN equipment_units u ON u.id = i.equipment_unit_id
			JOIN equipment e ON e.id = u.equipment_id
			WHERE p.kind = 'equipment' AND i.booking_id = p.id
		) names ON true
		ORDER BY CASE WHEN $2 = 'history' THEN p.starts_at END DESC,
		         CASE WHEN $2 <> 'history' THEN p.starts_at END ASC, p.kind, p.id
	`
	rows, err := r.pool.Query(ctx, query, userID, view, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]BookingSummary, 0)
	for rows.Next() {
		var b BookingSummary
		if err := rows.Scan(&b.ID, &b.Kind, &b.Title, &b.Status, &b.StartsAt, &b.EndsAt, &b.IssuedAt, &b.ReturnedAt, &b.TotalPrice); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}
