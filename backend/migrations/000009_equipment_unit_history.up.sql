CREATE TABLE equipment_unit_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    equipment_unit_id INTEGER NOT NULL REFERENCES equipment_units(id),
    action VARCHAR(30) NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
    previous_status VARCHAR(20),
    new_status VARCHAR(20),
    booking_id INTEGER REFERENCES equipment_bookings(id),
    reason VARCHAR(500),
    actor_user_id INTEGER REFERENCES users(id)
);

CREATE INDEX equipment_unit_history_unit_time_idx
    ON equipment_unit_history (equipment_unit_id, occurred_at DESC, id DESC);
