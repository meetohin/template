package repository

import (
	"context"
	"database/sql"
	"fmt"
	"template/internal/repository/db"
	"template/internal/repository/users"
)

type Repository interface {
	Users() users.Repository
	WithTx(ctx context.Context, fn func(tx Repository) error) error
}

type repository struct {
	conn  *sql.DB
	users *users.Repo
}

func New(conn *sql.DB) Repository {
	return newRepository(conn, db.New(conn))
}

func newRepository(conn *sql.DB, q db.Querier) *repository {
	return &repository{
		conn:  conn,
		users: users.NewRepo(q),
	}
}

func (r *repository) Users() users.Repository {
	return r.users
}

func (r *repository) WithTx(ctx context.Context, fn func(tx Repository) error) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	if err = fn(newRepository(r.conn, db.New(tx))); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
