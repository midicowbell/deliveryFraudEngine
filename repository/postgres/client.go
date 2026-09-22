package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type GraphRepository struct {
	pool *pgxpool.Pool
}

func NewGraphRepository(pool *pgxpool.Pool) *GraphRepository {
	return &GraphRepository{pool: pool}
}
