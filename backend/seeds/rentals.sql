DO $$
DECLARE
    seed_time timestamptz := date_trunc('minute', NOW());
    position_number integer;
    customer_ids integer[];
    kit_names text[] := ARRAY[
        'Горнолыжный стандарт', 'Горнолыжный премиум', 'Детский горнолыжный',
        'Сноубордический стандарт', 'Сноубордический премиум', 'Детский сноубордический'
    ];
    reserved_inventory text[] := ARRAY['SKI-REX-002', 'SKI-ATX-002', 'SKI-ATX-003'];
    booking_status text;
    booking_id integer;
    booking_start timestamptz;
    booking_end timestamptz;
    issue_time timestamptz;
    return_time timestamptz;
    duration_hours integer;
    unit_id integer;
    rate integer;
    item_category text;
    inventory text;
    kit equipment_sets%ROWTYPE;
    booked_kit_id integer;
    component record;
    component_number integer;
BEGIN
    SELECT array_agg(id ORDER BY id) INTO customer_ids FROM users WHERE role = 'client';
    IF cardinality(customer_ids) IS DISTINCT FROM 10 THEN
        RAISE EXCEPTION 'Для наполнения арендами нужно ровно 10 клиентов';
    END IF;

    FOR position_number IN 1..40 LOOP
        booking_status := CASE
            WHEN position_number <= 6 THEN 'pending'
            WHEN position_number <= 16 THEN 'confirmed'
            WHEN position_number <= 22 THEN 'issued'
            WHEN position_number <= 37 THEN 'returned'
            ELSE 'cancelled'
        END;
        duration_hours := 1 + position_number % 4;
        booking_start := CASE
            WHEN position_number = 1 THEN seed_time + INTERVAL '2 hours'
            WHEN position_number = 7 THEN seed_time - INTERVAL '1 hour'
            WHEN position_number IN (17, 18) THEN seed_time - INTERVAL '6 hours'
            WHEN booking_status = 'issued' THEN seed_time - INTERVAL '30 minutes'
            WHEN booking_status = 'returned' THEN seed_time - (position_number - 18) * INTERVAL '1 day'
            ELSE date_trunc('day', seed_time) + (1 + position_number % 10) * INTERVAL '1 day' + INTERVAL '10 hours'
        END;
        booking_end := booking_start + duration_hours * INTERVAL '1 hour';
        issue_time := CASE WHEN booking_status IN ('issued', 'returned') THEN booking_start + INTERVAL '5 minutes' END;
        return_time := CASE WHEN booking_status = 'returned' THEN booking_end + (position_number % 3 - 1) * INTERVAL '20 minutes' END;

        INSERT INTO equipment_bookings (user_id, starts_at, ends_at, status, total_price, created_at, issued_at, returned_at)
        VALUES (customer_ids[1 + (position_number - 1) % 10], booking_start, booking_end, booking_status, 0,
            LEAST(seed_time, booking_start - INTERVAL '1 day'), issue_time, return_time)
        RETURNING id INTO booking_id;

        IF position_number IN (2, 4, 8, 10, 12, 16, 19, 21, 23, 25, 27, 29, 31, 33, 35, 38, 40) THEN
            SELECT * INTO STRICT kit FROM equipment_sets
            WHERE name = kit_names[1 + (position_number / 2) % cardinality(kit_names)] AND is_active;
            rate := kit.price_per_hour;
            INSERT INTO booked_equipment_sets (booking_id, equipment_set_id, total_price)
            VALUES (booking_id, kit.id, rate * duration_hours)
            RETURNING id INTO booked_kit_id;

            FOR component IN
                SELECT equipment_category_id, quantity
                FROM equipment_set_items WHERE equipment_set_id = kit.id ORDER BY equipment_category_id
            LOOP
                FOR component_number IN 1..component.quantity LOOP
                    SELECT u.id INTO unit_id
                    FROM equipment_units u
                    JOIN equipment e ON e.id = u.equipment_id
                    WHERE e.category_id = component.equipment_category_id
                        AND e.sport_type IN (kit.sport_type, 'universal')
                        AND u.status = 'available'
                        AND NOT (u.inventory_number = ANY(reserved_inventory))
                        AND ((kit.age_group = 'child') = (u.inventory_number ~ '^(SKI-ATJ|SNB-BCH|SBT-RCJ|NBT-BGR|HLM-GLJ)-'))
                        AND NOT EXISTS (SELECT 1 FROM equipment_booking_items i WHERE i.equipment_unit_id = u.id)
                    ORDER BY u.inventory_number LIMIT 1;
                    IF NOT FOUND THEN
                        RAISE EXCEPTION 'Нет экземпляра для аренды %, комплект %, категория %',
                            position_number, kit.name, component.equipment_category_id;
                    END IF;

                    INSERT INTO equipment_booking_items (booking_id, equipment_unit_id, booked_set_id)
                    VALUES (booking_id, unit_id, booked_kit_id);
                END LOOP;
            END LOOP;
        ELSE
            -- Two later reservations intentionally use the units of the two overdue rentals.
            -- The third reserved inventory number is a free replacement of the same model and size.
            inventory := CASE
                WHEN position_number IN (1, 17) THEN 'SKI-REX-002'
                WHEN position_number IN (7, 18) THEN 'SKI-ATX-002'
            END;
            item_category := CASE
                WHEN position_number % 7 = 0 THEN 'boots'
                WHEN position_number % 7 = 1 THEN 'helmet'
                WHEN position_number % 2 = 0 THEN 'snowboard'
                ELSE 'ski'
            END;
            SELECT u.id, e.price_per_hour INTO STRICT unit_id, rate
            FROM equipment_units u
            JOIN equipment e ON e.id = u.equipment_id
            JOIN equipment_categories c ON c.id = e.category_id
            WHERE u.status = 'available'
                AND ((inventory IS NOT NULL AND u.inventory_number = inventory)
                    OR (inventory IS NULL AND c.code = item_category
                        AND u.inventory_number !~ '^(SKI-ATJ|SNB-BCH|SBT-RCJ|NBT-BGR|HLM-GLJ)-'
                        AND NOT (u.inventory_number = ANY(reserved_inventory))
                        AND NOT EXISTS (SELECT 1 FROM equipment_booking_items i WHERE i.equipment_unit_id = u.id)))
            ORDER BY u.inventory_number LIMIT 1;

            INSERT INTO equipment_booking_items (booking_id, equipment_unit_id, item_total_price)
            VALUES (booking_id, unit_id, rate * duration_hours);
        END IF;

        UPDATE equipment_bookings SET total_price = rate * duration_hours WHERE id = booking_id;
    END LOOP;
END $$;
