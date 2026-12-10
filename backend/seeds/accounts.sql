-- Проверка состава учётных записей и связей с услугами.
DO $$
BEGIN
    IF (SELECT count(*) FROM users WHERE role = 'admin') <> 1
        OR (SELECT count(*) FROM users WHERE role = 'instructor') <> 6
        OR (SELECT count(*) FROM users WHERE role = 'client') <> 10
        OR (SELECT count(*) FROM instructors) <> 6
        OR (SELECT count(*) FROM instructor_services) <> 16
    THEN
        RAISE EXCEPTION 'Не совпадает состав аккаунтов, инструкторов или назначенных услуг';
    END IF;
END $$;
