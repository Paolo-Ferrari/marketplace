package repository

import (
	"context"

	"github.com/Paolo-Ferrari/marketplace/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, name string) (model.User, error) {
	const query = `
		INSERT INTO users (name)
		VALUES ($1)
		RETURNING id, name, created_at
	`

	var user model.User
	if err := r.pool.QueryRow(ctx, query, name).Scan(
		&user.ID,
		&user.Name,
		&user.CreatedAt,
	); err != nil {
		return model.User{}, err
	}

	return user, nil
}
