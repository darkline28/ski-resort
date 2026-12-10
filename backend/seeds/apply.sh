#!/usr/bin/env bash
set -euo pipefail

action=$1
directory=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
database=${SEED_DB:?Укажите SEED_DB или POSTGRES_DB}
username=${POSTGRES_USER:?Укажите POSTGRES_USER}

if [[ ! $database =~ ^[[:alnum:]_]+$ || ! $username =~ ^[[:alnum:]_]+$ ]]; then
    echo 'Имя базы и пользователя PostgreSQL должно состоять из букв, цифр или подчёркиваний.' >&2
    exit 1
fi

if [[ $action == reset && ( $database != ski_resort_seed_test || ${CONFIRM_RESET:-} != "$database" ) ]]; then
    echo 'Очистка доступна только с SEED_DB=ski_resort_seed_test CONFIRM_RESET=ski_resort_seed_test.' >&2
    exit 1
fi

accounts=(seed_users.sql seed_clients.sql accounts.sql)

case "$action" in
    seed) files=(require_empty.sql seed_data.sql "${accounts[@]}") ;;
    reset) files=(reset_data.sql seed_data.sql "${accounts[@]}") ;;
    schedules) files=() ;;
    *) exit 1 ;;
esac

files+=(instructor_patterns.sql seed_schedules.sql)
if [[ $action != schedules ]]; then
    files+=(seed_bookings.sql rentals.sql seed_operations.sql verify_data.sql)
fi

for name in "${files[@]}"; do
    if [[ ! -f $directory/$name || ! -r $directory/$name || ! -s $directory/$name ]]; then
        printf 'Отсутствует или недоступен файл наполнения %s\n' "$name" >&2
        exit 1
    fi
done

umask 077
bundle=$(mktemp)
trap 'rm -f -- "$bundle"' EXIT
cat > "$bundle" <<'SQL'
\set VERBOSITY terse
SET search_path TO public;
SET TIME ZONE 'Europe/Moscow';

SELECT current_database() = :'seed_database' AS seed_db_matches \gset
\if :seed_db_matches
\else
DO $$ BEGIN RAISE EXCEPTION 'База не совпадает с SEED_DB'; END $$;
\endif

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM schema_migrations WHERE version >= 9 AND NOT dirty) THEN
        RAISE EXCEPTION 'Сначала примените миграции до версии 9';
    END IF;
END $$;

DO $$ BEGIN PERFORM pg_advisory_xact_lock(82416311); END $$;
SQL
if [[ $action != schedules ]]; then
    cat >> "$bundle" <<'SQL'
DO $$ BEGIN PERFORM pg_advisory_xact_lock(82416310); END $$;
LOCK TABLE users, instructors, instructor_services, services, instructor_schedules,
    lesson_bookings, instructor_time_off, equipment_categories, equipment, equipment_units,
    equipment_sets, equipment_set_items, equipment_bookings, booked_equipment_sets,
    equipment_booking_items, equipment_unit_history IN SHARE ROW EXCLUSIVE MODE;
SQL
fi
for name in "${files[@]}"; do
    cat -- "$directory/$name" >> "$bundle"
    printf '\nSET search_path TO public;\nSET TIME ZONE '\''Europe/Moscow'\'';\n' >> "$bundle"
done

docker compose exec -T postgres psql -X -q -U "$username" -d "$database" \
    -v ON_ERROR_STOP=1 -v "seed_database=$database" --single-transaction -f - < "$bundle"
