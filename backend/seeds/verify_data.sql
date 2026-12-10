DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM lesson_bookings b
        JOIN services s ON s.id = b.service_id
        WHERE b.total_price <> s.price OR b.ends_at - b.starts_at <> s.duration_minutes * INTERVAL '1 minute'
            OR NOT EXISTS (
                SELECT 1 FROM instructor_services i WHERE i.instructor_id = b.instructor_id AND i.service_id = b.service_id
            ) OR NOT EXISTS (
                SELECT 1 FROM instructor_schedules i WHERE i.instructor_id = b.instructor_id
                    AND b.starts_at >= i.starts_at AND b.ends_at <= i.ends_at
            )
            OR (b.status = 'confirmed' AND b.starts_at <= NOW())
            OR (b.status = 'completed' AND b.ends_at > NOW())
            OR (b.status = 'no_show' AND b.starts_at > NOW())
    ) THEN
        RAISE EXCEPTION 'Занятия не согласованы с услугами, датами или расписанием';
    END IF;

    IF (SELECT count(*) FROM equipment_bookings) <> 40
        OR (SELECT count(*) FROM equipment_bookings WHERE status = 'pending') <> 6
        OR (SELECT count(*) FROM equipment_bookings WHERE status = 'confirmed') <> 10
        OR (SELECT count(*) FROM equipment_bookings WHERE status = 'issued') <> 6
        OR (SELECT count(*) FROM equipment_bookings WHERE status = 'returned') <> 15
        OR (SELECT count(*) FROM equipment_bookings WHERE status = 'cancelled') <> 3
        OR (SELECT count(*) FROM equipment_bookings WHERE status = 'issued' AND ends_at < NOW()) <> 2
    THEN
        RAISE EXCEPTION 'Не совпадает распределение аренд по статусам';
    END IF;

    IF EXISTS (
        SELECT 1 FROM equipment_bookings b
        WHERE b.created_at >= b.starts_at
            OR mod(EXTRACT(EPOCH FROM b.ends_at - b.starts_at), 3600) <> 0
            OR (b.status IN ('issued', 'returned')) <> (b.issued_at IS NOT NULL)
            OR (b.status = 'returned') <> (b.returned_at IS NOT NULL)
            OR (b.issued_at IS NOT NULL AND (b.issued_at < b.starts_at OR b.issued_at >= b.ends_at OR b.issued_at > NOW()))
            OR (b.returned_at IS NOT NULL AND (b.returned_at < b.issued_at OR b.returned_at > NOW()))
            OR NOT EXISTS (SELECT 1 FROM equipment_booking_items i WHERE i.booking_id = b.id)
            OR b.total_price <> COALESCE((
                SELECT sum(i.item_total_price) FROM equipment_booking_items i WHERE i.booking_id = b.id
            ), 0) + COALESCE((
                SELECT sum(s.total_price) FROM booked_equipment_sets s WHERE s.booking_id = b.id
            ), 0)
    ) OR EXISTS (
        SELECT 1 FROM equipment_booking_items i
        JOIN equipment_units u ON u.id = i.equipment_unit_id
        JOIN equipment e ON e.id = u.equipment_id
        JOIN equipment_bookings b ON b.id = i.booking_id
        WHERE i.booked_set_id IS NULL
            AND i.item_total_price <> e.price_per_hour * EXTRACT(EPOCH FROM b.ends_at - b.starts_at) / 3600
    ) OR EXISTS (
        SELECT 1 FROM booked_equipment_sets k
        JOIN equipment_sets s ON s.id = k.equipment_set_id
        JOIN equipment_bookings b ON b.id = k.booking_id
        WHERE k.total_price <> s.price_per_hour * EXTRACT(EPOCH FROM b.ends_at - b.starts_at) / 3600
            OR EXISTS (
                SELECT 1 FROM equipment_booking_items i
                JOIN equipment_units u ON u.id = i.equipment_unit_id
                JOIN equipment e ON e.id = u.equipment_id
                WHERE i.booked_set_id = k.id AND (e.sport_type NOT IN (s.sport_type, 'universal')
                    OR NOT EXISTS (SELECT 1 FROM equipment_set_items x WHERE x.equipment_set_id = s.id
                        AND x.equipment_category_id = e.category_id))
            ) OR EXISTS (
                SELECT 1 FROM equipment_set_items x
                WHERE x.equipment_set_id = s.id AND x.quantity <> (
                    SELECT count(*) FROM equipment_booking_items i JOIN equipment_units u ON u.id = i.equipment_unit_id
                    JOIN equipment e ON e.id = u.equipment_id
                    WHERE i.booked_set_id = k.id AND e.category_id = x.equipment_category_id
                )
            )
    ) THEN
        RAISE EXCEPTION 'Некорректная стоимость, фактическое время или состав аренды';
    END IF;

    IF EXISTS (
        SELECT 1 FROM equipment_booking_items a JOIN equipment_booking_items c
            ON c.equipment_unit_id = a.equipment_unit_id AND a.booking_id < c.booking_id
        JOIN equipment_bookings x ON x.id = a.booking_id
        JOIN equipment_bookings y ON y.id = c.booking_id
        WHERE x.status <> 'cancelled' AND y.status <> 'cancelled'
            AND x.starts_at < y.ends_at AND x.ends_at > y.starts_at
    ) THEN
        RAISE EXCEPTION 'Обнаружено запрещённое пересечение плановых периодов аренды';
    END IF;

    IF (SELECT count(*) FROM equipment_bookings issued
        JOIN equipment_booking_items given ON given.booking_id = issued.id
        JOIN equipment_booking_items reserved ON reserved.equipment_unit_id = given.equipment_unit_id
        JOIN equipment_bookings blocked ON blocked.id = reserved.booking_id
        WHERE issued.status = 'issued' AND blocked.status IN ('confirmed', 'pending')
            AND blocked.starts_at >= issued.starts_at AND blocked.ends_at > NOW()
            AND (issued.ends_at < NOW() OR blocked.starts_at < issued.ends_at)) <> 2
    THEN
        RAISE EXCEPTION 'Ожидалось ровно два конфликта с физически выданными экземплярами';
    END IF;

    IF (SELECT count(*) FROM equipment_units WHERE status = 'maintenance') <> 5
        OR (SELECT count(*) FROM equipment_unit_history WHERE action = 'created') <> 150
        OR (SELECT count(*) FROM equipment_unit_history WHERE action = 'maintenance_started') <> 5
        OR EXISTS (
            SELECT 1 FROM equipment_units u JOIN equipment_booking_items i ON i.equipment_unit_id = u.id
            JOIN equipment_bookings b ON b.id = i.booking_id
            WHERE u.status = 'maintenance' AND
                (b.status = 'issued' OR (b.status IN ('pending', 'confirmed') AND b.ends_at > NOW()))
        )
        OR EXISTS (
            SELECT 1 FROM equipment_booking_items i JOIN equipment_bookings b ON b.id = i.booking_id
            CROSS JOIN LATERAL (VALUES ('issued', b.issued_at), ('returned', b.returned_at)) event(action, occurred_at)
            WHERE event.occurred_at IS NOT NULL AND (
                SELECT count(*) FROM equipment_unit_history h
                WHERE h.equipment_unit_id = i.equipment_unit_id AND h.booking_id = b.id
                    AND h.action = event.action AND h.occurred_at = event.occurred_at
            ) <> 1
        )
        OR NOT EXISTS (
            SELECT 1 FROM equipment_units spare JOIN equipment_units original
                ON original.equipment_id = spare.equipment_id AND original.size = spare.size
            WHERE spare.inventory_number = 'SKI-ATX-003' AND original.inventory_number = 'SKI-ATX-002'
                AND spare.status = 'available' AND NOT EXISTS (
                    SELECT 1 FROM equipment_booking_items i WHERE i.equipment_unit_id = spare.id
                )
        )
    THEN
        RAISE EXCEPTION 'Обслуживание, история или резервный экземпляр не прошли проверку';
    END IF;

    IF (SELECT count(*) FROM instructor_time_off) <> 6
        OR (SELECT count(DISTINCT instructor_id) FROM instructor_time_off) <> 6
        OR EXISTS (
            SELECT 1 FROM instructor_time_off t
            WHERE t.starts_at <= NOW()
                OR NOT EXISTS (
                    SELECT 1 FROM instructor_schedules s WHERE s.instructor_id = t.instructor_id
                        AND s.starts_at <= t.starts_at AND s.ends_at >= t.ends_at
                ) OR EXISTS (
                    SELECT 1 FROM lesson_bookings b WHERE b.instructor_id = t.instructor_id AND b.status = 'confirmed'
                        AND b.starts_at < t.ends_at AND b.ends_at > t.starts_at
                )
        )
    THEN
        RAISE EXCEPTION 'Недоступное время инструктора конфликтует с расписанием или занятиями';
    END IF;
END $$;
