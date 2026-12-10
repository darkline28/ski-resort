package admin

import "context"

type Dashboard struct {
	Clients             int
	ActiveInstructors   int
	UpcomingLessons     int
	CurrentLessons      int
	ActiveRentals       int
	OverdueRentals      int
	ConflictingBookings int
	TotalUnits          int
	AvailableUnits      int
	IssuedUnits         int
	MaintenanceUnits    int
}

func (s *Service) GetDashboard(ctx context.Context) (Dashboard, error) {
	return s.repo.GetDashboard(ctx)
}

func (r *PostgresRepository) GetDashboard(ctx context.Context) (Dashboard, error) {
	query := `
		WITH conflicts AS (` + rentalConflictsSQL + `),
		unit_usage AS (
			SELECT i.equipment_unit_id, bool_or(b.status = 'issued') AS issued
			FROM equipment_booking_items i JOIN equipment_bookings b ON b.id = i.booking_id
			WHERE b.status = 'issued' OR (b.status IN ('pending', 'confirmed') AND b.starts_at <= NOW() AND b.ends_at > NOW())
			GROUP BY i.equipment_unit_id
		), unit_counts AS (
			SELECT COUNT(*) AS total,
			       COUNT(*) FILTER (WHERE e.status = 'available' AND u.equipment_unit_id IS NULL) AS available,
			       COUNT(*) FILTER (WHERE u.issued) AS issued,
			       COUNT(*) FILTER (WHERE e.status = 'maintenance') AS maintenance
			FROM equipment_units e LEFT JOIN unit_usage u ON u.equipment_unit_id = e.id
		), lesson_counts AS (
			SELECT COUNT(*) FILTER (WHERE starts_at > NOW()) AS upcoming,
			       COUNT(*) FILTER (WHERE starts_at <= NOW() AND ends_at > NOW()) AS current
			FROM lesson_bookings WHERE status = 'confirmed'
		), rental_counts AS (
			SELECT COUNT(*) AS active, COUNT(*) FILTER (WHERE ends_at < NOW()) AS overdue
			FROM equipment_bookings WHERE status = 'issued'
		)
		SELECT (SELECT COUNT(*) FROM users WHERE role = 'client'),
		       (SELECT COUNT(*) FROM instructors WHERE is_active),
		       l.upcoming, l.current, r.active, r.overdue,
		       (SELECT COUNT(DISTINCT blocked_booking_id) FROM conflicts),
		       u.total, u.available, u.issued, u.maintenance
		FROM unit_counts u CROSS JOIN lesson_counts l CROSS JOIN rental_counts r`
	var d Dashboard
	err := r.pool.QueryRow(ctx, query).Scan(&d.Clients, &d.ActiveInstructors, &d.UpcomingLessons, &d.CurrentLessons, &d.ActiveRentals, &d.OverdueRentals, &d.ConflictingBookings, &d.TotalUnits, &d.AvailableUnits, &d.IssuedUnits, &d.MaintenanceUnits)
	return d, err
}
