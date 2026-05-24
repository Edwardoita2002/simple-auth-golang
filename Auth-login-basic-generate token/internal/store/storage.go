package store

import (
	"context"
	"database/sql"
	"time"
)

type Storage interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	SetUserOTP(ctx context.Context, userID int64, code string, expiration time.Time) error
	CreateOAuthUser(ctx context.Context, email, name string) (*User, error)
	GetUserByID(ctx context.Context, id int64) (*User, error)
}

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}
