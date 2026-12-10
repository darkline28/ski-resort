
-- ==========================================
-- 2. Категории снаряжения
-- ==========================================

INSERT INTO equipment_categories (name, code)
VALUES
    ('Лыжи', 'ski'),
    ('Сноуборды', 'snowboard'),
    ('Ботинки', 'boots'),
    ('Шлемы', 'helmet');


-- ==========================================
-- 3. Модели снаряжения
-- ==========================================

INSERT INTO equipment (
    category_id,
    name,
    description,
    price_per_hour,
    sport_type,
    image_url
)
SELECT
    c.id,
    v.name,
    v.description,
    v.price,
    v.sport_type,
    v.image_url
FROM (VALUES

    -- Горные лыжи
    ('ski', 'Atomic Redster X5',
     'Горные лыжи для подготовленных трасс', 650, 'ski', '/images/atomic-redster-x5.jpg'),

    ('ski', 'Rossignol Experience 76',
     'Универсальные горные лыжи', 550, 'ski', '/images/rossignol-experience-76.jpg'),

    ('ski', 'Salomon S/Max 8',
     'Горные лыжи для уверенного катания', 750, 'ski', '/images/salomon-s-max-8.jpg'),

    ('ski', 'Head Shape V4',
     'Горные лыжи для начинающих', 500, 'ski', '/images/head-shape-v4.jpg'),

    ('ski', 'Fischer RC4 The Curv',
     'Спортивные горные лыжи', 900, 'ski', '/images/fischer-rc4-the-curv.jpg'),

    ('ski', 'Atomic Redster J2',
     'Детские горные лыжи', 400, 'ski', '/images/atomic-redster-j2.jpg'),

    -- Сноуборды
    ('snowboard', 'Burton Custom',
     'Универсальный сноуборд', 750, 'snowboard', '/images/burton-custom.jpg'),

    ('snowboard', 'Salomon Sight',
     'Сноуборд для начинающих', 550, 'snowboard', '/images/salomon-sight.jpg'),

    ('snowboard', 'Nitro Prime',
     'Сноуборд для подготовленных трасс', 600, 'snowboard', '/images/nitro-prime.jpg'),

    ('snowboard', 'Jones Mountain Twin',
     'Универсальный сноуборд для опытных райдеров', 900, 'snowboard', '/images/jones-mountain-twin.jpg'),

    ('snowboard', 'Ride Agenda',
     'Сноуборд для освоения техники катания', 550, 'snowboard', '/images/ride-agenda.jpg'),

    ('snowboard', 'Burton Chopper',
     'Детский сноуборд', 400, 'snowboard', '/images/burton-chopper.jpg'),

    -- Горнолыжные ботинки
    ('boots', 'Salomon S/Pro 100',
     'Горнолыжные ботинки средней жёсткости', 350, 'ski', '/images/salomon-s-pro-100.jpg'),

    ('boots', 'Atomic Hawx Prime 110',
     'Горнолыжные ботинки для опытных лыжников', 450, 'ski', '/images/atomic-hawx-prime-110.jpg'),

    ('boots', 'Head Edge LYT 80',
     'Комфортные горнолыжные ботинки', 300, 'ski', '/images/head-edge-lyt-80.jpg'),

    ('boots', 'Rossignol Comp J4',
     'Детские горнолыжные ботинки', 250, 'ski', '/images/rossignol-comp-j4.jpg'),

    -- Сноубордические ботинки
    ('boots', 'Burton Moto',
     'Ботинки для начинающих сноубордистов', 300, 'snowboard', '/images/burton-moto.jpg'),

    ('boots', 'Salomon Dialogue',
     'Универсальные сноубордические ботинки', 400, 'snowboard', '/images/salomon-dialogue.jpg'),

    ('boots', 'Nitro Team',
     'Сноубордические ботинки для опытных райдеров', 450, 'snowboard', '/images/nitro-team.jpg'),

    ('boots', 'Burton Grom',
     'Детские сноубордические ботинки', 250, 'snowboard', '/images/burton-grom.jpg'),

    -- Шлемы
    ('helmet', 'Giro Ledge',
     'Универсальный защитный шлем', 200, 'universal', '/images/giro-ledge.jpg'),

    ('helmet', 'Smith Holt',
     'Защитный шлем для зимних видов спорта', 200, 'universal', '/images/smith-holt.jpg'),

    ('helmet', 'Salomon Brigade',
     'Защитный шлем с вентиляцией', 250, 'universal', '/images/salomon-brigade.jpg'),

    ('helmet', 'Giro Launch Junior',
     'Детский защитный шлем', 150, 'universal', '/images/giro-launch-junior.jpg')

) AS v(code, name, description, price, sport_type, image_url)
JOIN equipment_categories c
    ON c.code = v.code;


-- ==========================================
-- 4. Физические экземпляры снаряжения
-- ==========================================

INSERT INTO equipment_units (
    equipment_id,
    inventory_number,
    size,
    status,
    created_at
)
SELECT
    e.id,
    v.prefix || '-' || LPAD(u.num::TEXT, 3, '0'),
    u.size,
    'available',
    NOW() - INTERVAL '100 days'
FROM (VALUES

    -- Лыжи: 30 экземпляров
    ('Atomic Redster X5', 'SKI-ATX',
     ARRAY['160','165','165','170','175']),

    ('Rossignol Experience 76', 'SKI-REX',
     ARRAY['155','160','160','165','170']),

    ('Salomon S/Max 8', 'SKI-SSM',
     ARRAY['160','165','165','170','175']),

    ('Head Shape V4', 'SKI-HSV',
     ARRAY['150','155','155','160','165']),

    ('Fischer RC4 The Curv', 'SKI-FRC',
     ARRAY['165','170','170','175','180']),

    ('Atomic Redster J2', 'SKI-ATJ',
     ARRAY['100','110','120','120','130']),

    -- Сноуборды: 30 экземпляров
    ('Burton Custom', 'SNB-BCU',
     ARRAY['150','154','154','158','162']),

    ('Salomon Sight', 'SNB-SSI',
     ARRAY['145','150','150','155','158']),

    ('Nitro Prime', 'SNB-NPR',
     ARRAY['149','152','152','156','160']),

    ('Jones Mountain Twin', 'SNB-JMT',
     ARRAY['151','154','154','157','160']),

    ('Ride Agenda', 'SNB-RAG',
     ARRAY['145','149','149','152','155']),

    ('Burton Chopper', 'SNB-BCH',
     ARRAY['100','110','115','115','120']),

    -- Горнолыжные ботинки: 30 экземпляров
    ('Salomon S/Pro 100', 'SBT-SSP',
     ARRAY['38','39','40','41','42','42','43','44']),

    ('Atomic Hawx Prime 110', 'SBT-AHP',
     ARRAY['39','40','41','42','42','43','44','45']),

    ('Head Edge LYT 80', 'SBT-HEL',
     ARRAY['36','37','38','39','40','41','42']),

    ('Rossignol Comp J4', 'SBT-RCJ',
     ARRAY['30','31','32','33','33','34','35']),

    -- Сноубордические ботинки: 30 экземпляров
    ('Burton Moto', 'NBT-BMO',
     ARRAY['38','39','40','41','42','42','43','44']),

    ('Salomon Dialogue', 'NBT-SDI',
     ARRAY['39','40','41','42','42','43','44','45']),

    ('Nitro Team', 'NBT-NTE',
     ARRAY['37','38','39','40','41','42','43']),

    ('Burton Grom', 'NBT-BGR',
     ARRAY['30','31','32','33','33','34','35']),

    -- Шлемы: 30 экземпляров
    ('Giro Ledge', 'HLM-GLE',
     ARRAY['S','S','M','M','M','L','L','XL']),

    ('Smith Holt', 'HLM-SHO',
     ARRAY['S','S','M','M','M','L','L','XL']),

    ('Salomon Brigade', 'HLM-SBR',
     ARRAY['S','M','M','L','L','XL','XL']),

    ('Giro Launch Junior', 'HLM-GLJ',
     ARRAY['XS','XS','S','S','S','M','M'])

) AS v(equipment_name, prefix, sizes)
JOIN equipment e
    ON e.name = v.equipment_name
CROSS JOIN LATERAL
    UNNEST(v.sizes) WITH ORDINALITY AS u(size, num);


-- ==========================================
-- 5. Комплекты снаряжения
-- ==========================================

INSERT INTO equipment_sets (
    name,
    description,
    sport_type,
    age_group,
    price_per_hour,
    is_active
)
VALUES
    (
        'Горнолыжный стандарт',
        'Комплект для комфортного катания на горных лыжах',
        'ski', 'adult', 950, TRUE
    ),
    (
        'Горнолыжный премиум',
        'Горнолыжный комплект премиум-класса',
        'ski', 'adult', 1400, TRUE
    ),
    (
        'Детский горнолыжный',
        'Комплект горнолыжного снаряжения для детей',
        'ski', 'child', 650, TRUE
    ),
    (
        'Сноубордический стандарт',
        'Комплект для комфортного катания на сноуборде',
        'snowboard', 'adult', 1000, TRUE
    ),
    (
        'Сноубордический премиум',
        'Сноубордический комплект премиум-класса',
        'snowboard', 'adult', 1450, TRUE
    ),
    (
        'Детский сноубордический',
        'Комплект сноубордического снаряжения для детей',
        'snowboard', 'child', 650, TRUE
    );


-- ==========================================
-- 6. Состав комплектов
-- ==========================================

INSERT INTO equipment_set_items (
    equipment_set_id,
    equipment_category_id,
    quantity
)
SELECT
    es.id,
    c.id,
    1
FROM equipment_sets es
JOIN equipment_categories c
    ON c.code IN (es.sport_type, 'boots', 'helmet');


-- ==========================================
-- 7. Услуги инструкторов
-- ==========================================

INSERT INTO services (
    name,
    description,
    duration_minutes,
    price,
    is_active
)
VALUES
    (
        'Обучение горным лыжам с нуля',
        'Знакомство со снаряжением, освоение стойки, торможения и первых поворотов',
        60, 2000, TRUE
    ),
    (
        'Индивидуальное занятие на лыжах',
        'Персональное занятие с инструктором с учётом уровня подготовки',
        120, 3500, TRUE
    ),
    (
        'Обучение карвингу',
        'Совершенствование техники прохождения поворотов',
        90, 3000, TRUE
    ),
    (
        'Обучение сноуборду с нуля',
        'Освоение базовой стойки, торможения и поворотов',
        60, 2000, TRUE
    ),
    (
        'Индивидуальное занятие на сноуборде',
        'Персональное обучение и совершенствование техники катания',
        120, 3500, TRUE
    ),
    (
        'Детское занятие на лыжах',
        'Обучение детей основам горнолыжного спорта',
        60, 1800, TRUE
    ),
    (
        'Детское занятие на сноуборде',
        'Обучение детей основам катания на сноуборде',
        60, 1800, TRUE
    );


-- ==========================================
-- 8. Проверка корректности наполнения
-- ==========================================

DO $$
BEGIN
    IF (SELECT COUNT(*) FROM equipment_categories) <> 4
        OR (SELECT COUNT(*) FROM equipment) <> 24
        OR (SELECT COUNT(*) FROM equipment_units) <> 150
        OR (SELECT COUNT(*) FROM equipment_sets) <> 6
        OR (SELECT COUNT(*) FROM equipment_set_items) <> 18
        OR (SELECT COUNT(*) FROM services) <> 7
    THEN
        RAISE EXCEPTION 'Ошибка наполнения базы данных';
    END IF;
END $$;
