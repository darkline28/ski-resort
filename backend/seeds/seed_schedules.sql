SET search_path TO public;
SET TIME ZONE 'Europe/Moscow';

INSERT INTO instructor_schedules (
    instructor_id,
    starts_at,
    ends_at
)
SELECT
    i.id,
    (d.day::date + i.start_time) AT TIME ZONE 'Europe/Moscow',
    (d.day::date + i.end_time) AT TIME ZONE 'Europe/Moscow'
FROM seed_instructors i
CROSS JOIN generate_series(
    CURRENT_DATE - 30,
    CURRENT_DATE + 29,
    INTERVAL '1 day'
) AS d(day)
WHERE NOT (
    EXTRACT(ISODOW FROM d.day)::INTEGER = ANY(i.days_off)
)
AND NOT EXISTS (
    SELECT 1
    FROM instructor_schedules s
    WHERE s.instructor_id = i.id
    AND tstzrange(s.starts_at, s.ends_at, '[)')
        && tstzrange(
            (d.day::date + i.start_time) AT TIME ZONE 'Europe/Moscow',
            (d.day::date + i.end_time) AT TIME ZONE 'Europe/Moscow',
            '[)'
        )
);
