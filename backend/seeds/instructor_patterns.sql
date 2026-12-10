CREATE TEMP VIEW seed_instructors AS
SELECT i.id, v.roster_number, v.start_time, v.end_time, v.days_off
FROM (VALUES
    (1, 'Алексей Морозов', TIME '09:00', TIME '18:00', ARRAY[1,2]),
    (2, 'Иван Соколов', TIME '10:00', TIME '19:00', ARRAY[3,4]),
    (3, 'Мария Волкова', TIME '09:00', TIME '17:00', ARRAY[1,2]),
    (4, 'Дмитрий Орлов', TIME '11:00', TIME '19:00', ARRAY[4,5]),
    (5, 'Анна Смирнова', TIME '09:00', TIME '18:00', ARRAY[2,3]),
    (6, 'Максим Кузнецов', TIME '10:00', TIME '18:00', ARRAY[1,5])
) AS v(roster_number, name, start_time, end_time, days_off)
JOIN users u ON u.name = v.name AND u.role = 'instructor'
JOIN instructors i ON i.user_id = u.id;

DO $$
BEGIN
    IF (SELECT count(*) FROM seed_instructors) <> 6
        OR (SELECT count(DISTINCT roster_number) FROM seed_instructors) <> 6
    THEN
        RAISE EXCEPTION 'Не удалось однозначно определить шесть инструкторов для расписания';
    END IF;
END $$;
