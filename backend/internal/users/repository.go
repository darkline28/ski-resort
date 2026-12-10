package users

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, user User) (int, error) {
	query := `INSERT INTO users (name, email, phone, password_hash, role) VALUES ($1, $2, $3, $4, $5) RETURNING id`

	var id int

	row := r.pool.QueryRow(ctx, query, user.Name, user.Email, user.Phone, user.PasswordHash, user.Role)

	err := row.Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil

}

func (r *PostgresRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	query := `SELECT id, name, email, phone, role, password_hash
		FROM users
		WHERE email = $1
	`

	var user User

	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.Role,
		&user.PasswordHash,
	)
	if err != nil {
		return User{}, err
	}

	return user, nil

}

func (r *PostgresRepository) GetByID(ctx context.Context, id int) (User, error) {
	query := `SELECT id, name, email, phone, role FROM users WHERE id = $1`
	row := r.pool.QueryRow(ctx, query, id)
	var user User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.Role)
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (r *PostgresRepository) UpdateProfile(ctx context.Context, id int, name, email, phone *string) (User, error) {
	query := `
		UPDATE users
		SET name = COALESCE($2, name),
		    email = COALESCE($3, email),
		    phone = COALESCE($4, phone)
		WHERE id = $1
		RETURNING id, name, email, phone, role
	`

	var user User
	err := r.pool.QueryRow(ctx, query, id, name, email, phone).Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.Role)
	return user, err
}

func (r *PostgresRepository) GetPasswordHash(ctx context.Context, id int) (string, error) {
	var hash string
	err := r.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, id).Scan(&hash)
	return hash, err
}

func (r *PostgresRepository) UpdatePasswordHash(ctx context.Context, id int, oldHash, newHash string) (bool, error) {
	query := `UPDATE users SET password_hash = $3 WHERE id = $1 AND password_hash = $2`
	result, err := r.pool.Exec(ctx, query, id, oldHash, newHash)
	return result.RowsAffected() == 1, err
}
