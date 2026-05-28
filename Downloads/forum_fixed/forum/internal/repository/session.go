package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (r *SessionRepo) Create(userID string, duration time.Duration) (*Session, error) {
	id := uuid.New().String()
	expiresAt := time.Now().Add(duration)

	_, err := r.db.Exec(
		"INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)",
		id, userID, expiresAt,
	)
	if err != nil {
		return nil, err
	}

	return &Session{ID: id, UserID: userID, ExpiresAt: expiresAt}, nil
}

func (r *SessionRepo) GetByToken(token string) (*Session, error) {
	s := &Session{}
	err := r.db.QueryRow(
		"SELECT id, user_id, expires_at FROM sessions WHERE id = ?", token,
	).Scan(&s.ID, &s.UserID, &s.ExpiresAt)
	if err != nil {
		return nil, err
	}

	if time.Now().After(s.ExpiresAt) {
		r.Delete(token)
		return nil, sql.ErrNoRows
	}

	return s, nil
}

func (r *SessionRepo) Delete(token string) error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE id = ?", token)
	return err
}

func (r *SessionRepo) DeleteByUser(userID string) error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}

func (r *SessionRepo) DeleteExpired() error {
	_, err := r.db.Exec("DELETE FROM sessions WHERE expires_at < ?", time.Now())
	return err
}
