SET search_path TO public;
SET TIME ZONE 'Europe/Moscow';

-- Бронирования занятий с инструкторами

WITH clients AS (
    SELECT
        id,
        ROW_NUMBER() OVER (ORDER BY id) AS rn
    FROM users
    WHERE role = 'client'
),

past_schedules AS (
    SELECT
        instructor_id,
        starts_at,
        ends_at,
        ROW_NUMBER() OVER (
            PARTITION BY instructor_id
            ORDER BY starts_at DESC
        ) AS rn
    FROM instructor_schedules
    WHERE ends_at < NOW()
),

future_schedules AS (
    SELECT
        instructor_id,
        starts_at,
        ends_at,
        ROW_NUMBER() OVER (
            PARTITION BY instructor_id
            ORDER BY starts_at
        ) AS rn
    FROM instructor_schedules
    WHERE starts_at > NOW()
),

booking_plan AS (
    SELECT *
    FROM (VALUES

        -- Подтверждённые занятия
        (1, 1, 1, 1, 'future', 'confirmed'),
        (2, 1, 2, 2, 'future', 'confirmed'),
        (3, 2, 4, 1, 'future', 'confirmed'),
        (4, 2, 5, 2, 'future', 'confirmed'),
        (5, 3, 1, 1, 'future', 'confirmed'),
        (6, 3, 6, 2, 'future', 'confirmed'),
        (7, 4, 2, 1, 'future', 'confirmed'),
        (8, 4, 3, 2, 'future', 'confirmed'),
        (9, 5, 1, 1, 'future', 'confirmed'),
        (10, 5, 5, 2, 'future', 'confirmed'),
        (1, 6, 4, 3, 'future', 'confirmed'),
        (2, 6, 7, 4, 'future', 'confirmed'),

        -- Завершённые занятия
        (1, 1, 1, 1, 'past', 'completed'),
        (2, 1, 2, 2, 'past', 'completed'),
        (3, 2, 4, 1, 'past', 'completed'),
        (4, 2, 5, 2, 'past', 'completed'),
        (5, 3, 1, 1, 'past', 'completed'),
        (6, 3, 6, 2, 'past', 'completed'),
        (7, 4, 2, 1, 'past', 'completed'),
        (8, 4, 3, 2, 'past', 'completed'),
        (9, 5, 2, 1, 'past', 'completed'),
        (10, 5, 5, 2, 'past', 'completed'),
        (1, 6, 4, 3, 'past', 'completed'),
        (2, 6, 7, 4, 'past', 'completed'),

        -- Отменённые занятия
        (3, 1, 1, 5, 'past', 'cancelled'),
        (4, 2, 4, 5, 'past', 'cancelled'),
        (5, 3, 6, 5, 'future', 'cancelled'),
        (6, 4, 3, 5, 'future', 'cancelled'),

        -- Неявка клиента
        (7, 5, 1, 5, 'past', 'no_show'),
        (8, 6, 7, 5, 'past', 'no_show')

    ) AS v(
        client_number,
        roster_number,
        service_number,
        schedule_number,
        period,
        status
    )
),

numbered_services AS (
    SELECT
        id,
        duration_minutes,
        price,
        ROW_NUMBER() OVER (
            ORDER BY CASE name
                WHEN 'Обучение горным лыжам с нуля' THEN 1
                WHEN 'Индивидуальное занятие на лыжах' THEN 2
                WHEN 'Обучение карвингу' THEN 3
                WHEN 'Обучение сноуборду с нуля' THEN 4
                WHEN 'Индивидуальное занятие на сноуборде' THEN 5
                WHEN 'Детское занятие на лыжах' THEN 6
                WHEN 'Детское занятие на сноуборде' THEN 7
            END
        ) AS rn
    FROM services
),

prepared AS (
    SELECT
        c.id AS user_id,
        i.id AS instructor_id,
        s.id AS service_id,
        COALESCE(ps.starts_at, fs.starts_at) AS starts_at,
        COALESCE(ps.ends_at, fs.ends_at) AS shift_end,
        s.duration_minutes,
        s.price,
        p.status
    FROM booking_plan p
    JOIN clients c ON c.rn = p.client_number
    JOIN seed_instructors i ON i.roster_number = p.roster_number
    JOIN numbered_services s ON s.rn = p.service_number
    JOIN instructor_services ins
        ON ins.instructor_id = i.id
        AND ins.service_id = s.id
    LEFT JOIN past_schedules ps
        ON p.period = 'past'
        AND ps.instructor_id = i.id
        AND ps.rn = p.schedule_number
    LEFT JOIN future_schedules fs
        ON p.period = 'future'
        AND fs.instructor_id = i.id
        AND fs.rn = p.schedule_number
)

INSERT INTO lesson_bookings (
    user_id,
    instructor_id,
    service_id,
    starts_at,
    ends_at,
    status,
    total_price,
    created_at
)
SELECT
    user_id,
    instructor_id,
    service_id,
    starts_at,
    starts_at + duration_minutes * INTERVAL '1 minute',
    status,
    price,
    LEAST(NOW(), starts_at - INTERVAL '2 days')
FROM prepared
WHERE starts_at IS NOT NULL
AND starts_at + duration_minutes * INTERVAL '1 minute'
    <= shift_end;


-- Проверка количества занятий

DO $$
BEGIN
    IF (SELECT COUNT(*) FROM lesson_bookings) <> 30
        OR (SELECT COUNT(*) FROM lesson_bookings
            WHERE status = 'confirmed') <> 12
        OR (SELECT COUNT(*) FROM lesson_bookings
            WHERE status = 'completed') <> 12
        OR (SELECT COUNT(*) FROM lesson_bookings
            WHERE status = 'cancelled') <> 4
        OR (SELECT COUNT(*) FROM lesson_bookings
            WHERE status = 'no_show') <> 2
    THEN
        RAISE EXCEPTION 'Ошибка наполнения занятий';
    END IF;
END $$;
