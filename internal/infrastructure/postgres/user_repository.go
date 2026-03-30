package postgres

import (
	"context"
	"database/sql"
	"gocore/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, email string) (*domain.User, error) {
	var id int
	query := "INSERT INTO users (email) VALUES ($1) RETURNING id"
	err := r.db.QueryRowContext(ctx, query, email).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &domain.User{ID: id, Email: email}, nil
}

func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, email FROM users ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
