CREATE TABLE instructor_time_off (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instructor_id INTEGER NOT NULL REFERENCES instructors(id),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    reason VARCHAR(500),
    CHECK (starts_at < ends_at),
    CONSTRAINT instructor_time_off_no_overlap EXCLUDE USING gist (
        instructor_id WITH =,
        tstzrange(starts_at, ends_at, '[)') WITH &&
    )
);

CREATE INDEX instructor_time_off_instructor_start_idx ON instructor_time_off (instructor_id, starts_at, id);
