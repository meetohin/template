package users

import (
	"context"
	"fmt"
	"template/internal/repository/db"

	"github.com/google/uuid"
)

type Repository interface {
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (db.User, error)
	ListUsers(ctx context.Context) ([]db.User, error)
}

type Repo struct {
	q db.Querier
}

func NewRepo(conn db.Querier) *Repo {
	return &Repo{q: conn}
}

func (r *Repo) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	user, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		return db.User{}, fmt.Errorf("create users: %w", err)
	}
	return user, nil
}

func (r *Repo) GetUser(ctx context.Context, id uuid.UUID) (db.User, error) {
	user, err := r.q.GetUser(ctx, id)
	if err != nil {
		return db.User{}, fmt.Errorf("get users %s: %w", id, err)
	}
	return user, nil

}

func (r *Repo) ListUsers(ctx context.Context) ([]db.User, error) {
	users, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}
