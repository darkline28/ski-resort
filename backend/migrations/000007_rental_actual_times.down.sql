DROP INDEX IF EXISTS idx_equipment_bookings_overdue;

ALTER TABLE equipment_bookings
    DROP CONSTRAINT rental_actual_time_order,
    DROP COLUMN returned_at,
    DROP COLUMN issued_at;