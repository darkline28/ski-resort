INSERT INTO users (name, email, phone, password_hash, role)
VALUES
    ('Администратор', 'admin@gmail.com', '+79990000000', '$2a$10$4bP9w.3.51HWZ5c5zxUMMOZ7T47uDeXz78VdVIeXG1ZaznpyzYj2O', 'admin'),
    ('Алексей Морозов', 'alexmor@mail.ru', '+79034023223', '$2a$10$nxHx77Wu91i15viZS3dPkuoBDi.IWOZZQxQVZny5MtNWCxf6pEwqS', 'instructor'),
    ('Иван Соколов', 'Ivan@gmail.com', '+79287541212', '$2a$10$SF17ipXDt/dLYZ81yY/.k.AbM7/BnFbSB8gXhtzB7zmmwQrRrz9BG', 'instructor'),
    ('Мария Волкова', 'Maria@gmail.com', '+79289008978', '$2a$10$nXNnPybiw9718I4N6etqWOagtjlBidIStrrCkTmUGs.5HrtoSdoji', 'instructor'),
    ('Дмитрий Орлов', 'dmitry@gmail.com', '+79412341112', '$2a$10$DZo7xvCig3D9NOOGL8YnMOc53mUk8cXIaTDWTtCPtA89.zYksebyu', 'instructor'),
    ('Анна Смирнова', 'anna@gmail.com', '+79004312567', '$2a$10$uuK6CP9iRQb7n5TO6CVgI.EybIkZCYl.BL5kf39R7Y8xkq8vf0PAO', 'instructor'),
    ('Максим Кузнецов', 'maxim@gmail.com', '+79031334554', '$2a$10$Z1JrazmKELscw9BtHcrqIOfWzkaY26QBFjmRtO34VNOd3VRfgQin.', 'instructor');

INSERT INTO instructors (user_id, specialization, description, experience_years, is_active, image_url)
SELECT u.id, p.specialization, p.description, p.experience_years, p.is_active, p.image_url
FROM (VALUES
    ('alexmor@mail.ru', 'Горные лыжи', 'Обучает начинающих и опытных лыжников. Помогает освоить базовую технику катания и уверенно чувствовать себя на склоне', 8, true, '/images/instructor-alexey.jpg'),
    ('Ivan@gmail.com', 'Сноуборд', 'Обучает катанию на сноуборде с нуля, помогает совершенствовать технику поворотов и уверенно спускаться по трассам', 6, true, '/images/instructor-ivan.jpg'),
    ('Maria@gmail.com', 'Горные лыжи, детское обучение', 'Специализируется на обучении детей и начинающих лыжников. Подбирает индивидуальный подход к каждому ученику', 5, true, '/images/instructor-maria.jpg'),
    ('dmitry@gmail.com', 'Горные лыжи, карвинг', 'Опытный инструктор по горным лыжам. Специализируется на карвинге, совершенствовании техники и подготовке к сложным трассам.', 10, true, '/images/instructor-dmitry.jpg'),
    ('anna@gmail.com', 'Горные лыжи и сноуборд', 'Универсальный инструктор по горным лыжам и сноуборду. Проводит индивидуальные занятия для учеников с разным уровнем подготовки.', 7, true, '/images/instructor-anna.jpg'),
    ('maxim@gmail.com', 'Сноуборд, детское обучение', 'Проводит занятия по сноуборду для детей и взрослых. Помогает освоить основные навыки безопасного катания.', 4, true, '/images/instructor-maxim.jpg')
) AS p(email, specialization, description, experience_years, is_active, image_url)
JOIN users u ON u.email = p.email;

INSERT INTO instructor_services (instructor_id, service_id)
SELECT i.id, s.id
FROM (VALUES
    ('alexmor@mail.ru', 'Обучение горным лыжам с нуля'),
    ('alexmor@mail.ru', 'Индивидуальное занятие на лыжах'),
    ('Ivan@gmail.com', 'Обучение сноуборду с нуля'),
    ('Ivan@gmail.com', 'Индивидуальное занятие на сноуборде'),
    ('Maria@gmail.com', 'Обучение горным лыжам с нуля'),
    ('Maria@gmail.com', 'Индивидуальное занятие на лыжах'),
    ('Maria@gmail.com', 'Детское занятие на лыжах'),
    ('dmitry@gmail.com', 'Индивидуальное занятие на лыжах'),
    ('dmitry@gmail.com', 'Обучение карвингу'),
    ('anna@gmail.com', 'Обучение горным лыжам с нуля'),
    ('anna@gmail.com', 'Индивидуальное занятие на лыжах'),
    ('anna@gmail.com', 'Обучение сноуборду с нуля'),
    ('anna@gmail.com', 'Индивидуальное занятие на сноуборде'),
    ('maxim@gmail.com', 'Обучение сноуборду с нуля'),
    ('maxim@gmail.com', 'Индивидуальное занятие на сноуборде'),
    ('maxim@gmail.com', 'Детское занятие на сноуборде')
) AS v(email, service_name)
JOIN users u ON u.email = v.email
JOIN instructors i ON i.user_id = u.id
JOIN services s ON s.name = v.service_name;
