package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ErrUnauthorized is returned when credentials or a session token are invalid.
var ErrUnauthorized = errors.New("unauthorized")

// dummyHash is compared when an email is not found so login timing stays uniform.
var dummyHash = []byte("$2a$10$7EqJtq98hPqEX7fNZaFWoO5r5J9Q8f9J0K5X7Y8Z9a0b1c2d3e4fG")

// CreateUser inserts a new user with a bcrypt-hashed password.
func (s *Store) CreateUser(ctx context.Context, email, fullName, password string, isSuperuser bool) (User, error) {
	email = normalizeEmail(email)
	if email == "" {
		return User{}, errors.New("email is required")
	}
	if len(password) < 8 {
		return User{}, errors.New("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	var u User
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO users (email, full_name, hashed_password, is_active, is_superuser)
		VALUES (?, ?, ?, 1, ?)
		RETURNING id, email, full_name, hashed_password, is_active, is_superuser, created_at
	`, email, strings.TrimSpace(fullName), string(hash), isSuperuser).Scan(
		&u.ID, &u.Email, &u.FullName, &u.HashedPassword, &u.IsActive, &u.IsSuperuser, &u.CreatedAt,
	)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

// UpsertAdmin creates an active superuser or updates their password and name if
// the email already exists. Used by `site create-admin`.
func (s *Store) UpsertAdmin(ctx context.Context, email, fullName, password string) (User, error) {
	email = normalizeEmail(email)
	if email == "" {
		return User{}, errors.New("email is required")
	}
	if len(password) < 8 {
		return User{}, errors.New("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	var u User
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO users (email, full_name, hashed_password, is_active, is_superuser)
		VALUES (?, ?, ?, 1, 1)
		ON CONFLICT(email) DO UPDATE SET
			full_name = CASE WHEN excluded.full_name != '' THEN excluded.full_name ELSE users.full_name END,
			hashed_password = excluded.hashed_password,
			is_active = 1,
			is_superuser = 1
		RETURNING id, email, full_name, hashed_password, is_active, is_superuser, created_at
	`, email, strings.TrimSpace(fullName), string(hash)).Scan(
		&u.ID, &u.Email, &u.FullName, &u.HashedPassword, &u.IsActive, &u.IsSuperuser, &u.CreatedAt,
	)
	if err != nil {
		return User{}, fmt.Errorf("upsert admin: %w", err)
	}
	return u, nil
}

// AuthenticateUser verifies email and password for an active user.
func (s *Store) AuthenticateUser(ctx context.Context, email, password string) (User, error) {
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return User{}, ErrUnauthorized
	}

	var u User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, email, full_name, hashed_password, is_active, is_superuser, created_at
		FROM users
		WHERE lower(email) = ?
	`, email).Scan(
		&u.ID, &u.Email, &u.FullName, &u.HashedPassword, &u.IsActive, &u.IsSuperuser, &u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.HashedPassword), []byte(password)); err != nil {
		return User{}, ErrUnauthorized
	}
	if !u.IsActive {
		return User{}, ErrUnauthorized
	}
	return u, nil
}

// CreateSession generates a random session token, stores its SHA-256 digest,
// and returns the raw token for the HTTP-only cookie.
func (s *Store) CreateSession(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	raw := hex.EncodeToString(buf)
	sum := hashToken(raw)
	expires := time.Now().UTC().Add(ttl).Format("2006-01-02T15:04:05Z")

	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)
	`, sum, userID, expires); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return raw, nil
}

// GetSessionUser returns the active user for a valid, non-expired session token.
func (s *Store) GetSessionUser(ctx context.Context, rawToken string) (User, error) {
	if strings.TrimSpace(rawToken) == "" {
		return User{}, ErrUnauthorized
	}
	sum := hashToken(rawToken)
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")

	var u User
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.email, u.full_name, u.hashed_password, u.is_active, u.is_superuser, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = ? AND s.expires_at > ? AND u.is_active = 1
	`, sum, now).Scan(
		&u.ID, &u.Email, &u.FullName, &u.HashedPassword, &u.IsActive, &u.IsSuperuser, &u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, err
	}
	return u, nil
}

// DeleteSession revokes a single session token.
func (s *Store) DeleteSession(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, hashToken(rawToken))
	return err
}

// ListUsers returns all users ordered by ID.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, email, full_name, hashed_password, is_active, is_superuser, created_at
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &u.HashedPassword, &u.IsActive, &u.IsSuperuser, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// SetUserActive enables or disables a user account. Disabling also removes
// their active sessions so access is revoked immediately.
func (s *Store) SetUserActive(ctx context.Context, userID int64, active bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE users SET is_active = ? WHERE id = ?`, active, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if !active {
		if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
