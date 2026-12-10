DO $$
DECLARE
    name text;
    populated boolean;
BEGIN
    FOREACH name IN ARRAY ARRAY[
        'users', 'instructors', 'instructor_services', 'services', 'instructor_schedules',
        'lesson_bookings', 'instructor_time_off', 'equipment_categories', 'equipment', 'equipment_units',
        'equipment_sets', 'equipment_set_items', 'equipment_bookings', 'booked_equipment_sets',
        'equipment_booking_items', 'equipment_unit_history'
    ]
    LOOP
        EXECUTE format('SELECT EXISTS (SELECT 1 FROM public.%I)', name) INTO populated;
        IF populated THEN
            RAISE EXCEPTION 'Начальное наполнение требует пустой базы. Таблица % уже содержит данные.', name;
        END IF;
    END LOOP;
END $$;
