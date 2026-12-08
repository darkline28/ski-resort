ALTER TABLE lesson_bookings
ADD CONSTRAINT lesson_user_no_overlap
EXCLUDE USING gist (
    user_id WITH =,
    tstzrange(starts_at, ends_at, '[)') WITH &&
)
WHERE (status IN ('confirmed', 'completed', 'no_show'));