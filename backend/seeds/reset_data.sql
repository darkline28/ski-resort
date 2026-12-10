DO $$
BEGIN
    IF current_database() <> 'ski_resort_seed_test' THEN
        RAISE EXCEPTION 'Очистка разрешена только в ski_resort_seed_test';
    END IF;
END $$;

TRUNCATE TABLE
    equipment_unit_history,
    equipment_booking_items,
    booked_equipment_sets,
    equipment_bookings,
    lesson_bookings,
    instructor_time_off,
    instructor_schedules,
    instructor_services,
    instructors,
    equipment_set_items,
    equipment_sets,
    equipment_units,
    equipment,
    equipment_categories,
    services,
    users
RESTART IDENTITY;
