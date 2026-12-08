ALTER TABLE equipment
ADD COLUMN sport_type VARCHAR(20);

-- Горнолыжное и сноубордическое снаряжение
UPDATE equipment e
SET sport_type = c.code
FROM equipment_categories c
WHERE e.category_id = c.id
    AND c.code IN ('ski', 'snowboard');

-- Универсальное снаряжение
UPDATE equipment e
SET sport_type = 'universal'
FROM equipment_categories c
WHERE e.category_id = c.id
    AND c.code IN (
        'helmet', 'jacket', 'pants', 'goggles'
    );

-- Лыжные ботинки
UPDATE equipment e
SET sport_type = 'ski'
FROM equipment_categories c
WHERE e.category_id = c.id
    AND c.code = 'boots'
    AND e.name ILIKE '%лыж%';

-- Сноубордические ботинки
UPDATE equipment e
SET sport_type = 'snowboard'
FROM equipment_categories c
WHERE e.category_id = c.id
    AND c.code = 'boots'
    AND e.name ILIKE '%сноуборд%';

-- Ограничения
ALTER TABLE equipment
ALTER COLUMN sport_type SET NOT NULL;

ALTER TABLE equipment
ADD CONSTRAINT equipment_sport_type_check
CHECK (sport_type IN ('ski', 'snowboard', 'universal'));