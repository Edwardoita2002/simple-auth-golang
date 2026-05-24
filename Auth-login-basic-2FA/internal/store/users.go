package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"
)

var (
	ErrDuplicateEmail = errors.New("email already exists")
)

type User struct {
	ID            int64     `json:"id"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	OTPCode       string    `json:"-"`
	OTPExpiration time.Time `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *PostgresStorage) CreateUser(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (email, password_hash) 
		VALUES ($1, $2) 
		RETURNING id, created_at
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.Password,
	).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrDuplicateEmail
		}
		return err
	}

	return nil
}

func (s *PostgresStorage) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, email, password_hash, otp_code, otp_expiration, created_at 
		FROM users 
		WHERE email = $1
	`

	user := &User{}
	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.OTPCode,
		&user.OTPExpiration,
		&user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *PostgresStorage) SetUserOTP(ctx context.Context, userID int64, code string, expiration time.Time) error {
	query := `
		UPDATE users 
		SET otp_code = $1, otp_expiration = $2 
		WHERE id = $3
	`

	_, err := s.db.ExecContext(ctx, query, code, expiration, userID)

	return err
}
