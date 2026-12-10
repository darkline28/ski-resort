package rental

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

type rentalUnit struct {
	ID           int
	EquipmentID  int
	Name         string
	Size         string
	PricePerHour int
}

var (
	ErrEquipmentUnavailable = errors.New("equipment unavailable")
	ErrEquipmentNotFound    = errors.New("equipment not found")
	ErrEquipmentSetNotFound = errors.New("equipment set not found")
	ErrEquipmentSetInactive = errors.New("equipment set is inactive")
	ErrInvalidSetSizes      = errors.New("invalid equipment set sizes")
	ErrInvalidRentalInput   = errors.New("invalid rental input")
	ErrRentalCannotCancel   = errors.New("rental cannot be cancelled")
)
