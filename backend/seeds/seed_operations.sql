INSERT INTO instructor_time_off (instructor_id, starts_at, ends_at, reason)
SELECT i.id, slot.starts_at, slot.ends_at, 'Перерыв'
FROM seed_instructors i
CROSS JOIN LATERAL (
    SELECT s.starts_at + INTERVAL '4 hours' AS starts_at, s.starts_at + INTERVAL '5 hours' AS ends_at
    FROM instructor_schedules s
    WHERE s.instructor_id = i.id AND s.starts_at > NOW()
        AND s.starts_at + INTERVAL '5 hours' <= s.ends_at
        AND NOT EXISTS (
            SELECT 1 FROM lesson_bookings b
            WHERE b.instructor_id = i.id AND b.status = 'confirmed'
                AND b.starts_at < s.starts_at + INTERVAL '5 hours'
                AND b.ends_at > s.starts_at + INTERVAL '4 hours'
        )
    ORDER BY s.starts_at, s.id LIMIT 1
) slot;

INSERT INTO equipment_unit_history (equipment_unit_id, action, occurred_at, new_status, actor_user_id)
SELECT u.id, 'created', u.created_at, 'available', a.id
FROM equipment_units u CROSS JOIN (SELECT id FROM users WHERE role = 'admin') a;

INSERT INTO equipment_unit_history (equipment_unit_id, action, occurred_at, booking_id, actor_user_id)
SELECT item.equipment_unit_id, event.action, event.occurred_at, b.id, a.id
FROM equipment_bookings b JOIN equipment_booking_items item ON item.booking_id = b.id
CROSS JOIN LATERAL (VALUES ('issued', b.issued_at), ('returned', b.returned_at)) event(action, occurred_at)
CROSS JOIN (SELECT id FROM users WHERE role = 'admin') a
WHERE event.occurred_at IS NOT NULL;

WITH selected AS (
    SELECT u.id FROM equipment_units u
    WHERE u.status = 'available' AND u.inventory_number <> 'SKI-ATX-003'
        AND NOT EXISTS (
            SELECT 1 FROM equipment_booking_items i JOIN equipment_bookings b ON b.id = i.booking_id
            WHERE i.equipment_unit_id = u.id
                AND (b.status = 'issued' OR (b.status IN ('pending', 'confirmed') AND b.ends_at > NOW()))
        )
    ORDER BY u.inventory_number
    LIMIT 5
), updated AS (
    UPDATE equipment_units u SET status = 'maintenance'
    FROM selected WHERE u.id = selected.id
    RETURNING u.id
)
INSERT INTO equipment_unit_history (equipment_unit_id, action, previous_status, new_status, reason, actor_user_id)
SELECT u.id, 'maintenance_started', 'available', 'maintenance', 'Осмотр после проката', a.id
FROM updated u CROSS JOIN (SELECT id FROM users WHERE role = 'admin') a;
