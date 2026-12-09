ALTER TABLE equipment_bookings
    ADD COLUMN issued_at TIMESTAMPTZ,
    ADD COLUMN returned_at TIMESTAMPTZ;

ALTER TABLE equipment_bookings
    ADD CONSTRAINT rental_actual_time_order
    CHECK (returned_at IS NULL OR returned_at >= issued_at);

CREATE INDEX idx_equipment_bookings_overdue
    ON equipment_bookings (ends_at)
    WHERE status = 'issued';