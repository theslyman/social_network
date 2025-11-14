package db

import (
	"context"
	"database/sql"
	"time"
)

type Session struct {
	ID        string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

type SessionStore struct {
	db *sql.DB
}

func NewSessionStore(db *sql.DB) *SessionStore {
	return &SessionStore{db: db}
}

func (s *SessionStore) Create(ctx context.Context, session *Session) error {
	const query = `
        INSERT INTO sessions (id, user_id, expires_at)
        VALUES (?, ?, ?)`

	if _, err := s.db.ExecContext(ctx, query, session.ID, session.UserID, session.ExpiresAt.UTC()); err != nil {
		return err
	}

	return s.populateTimestamps(ctx, session)
}

func (s *SessionStore) populateTimestamps(ctx context.Context, session *Session) error {
	const query = `
        SELECT created_at
        FROM sessions
        WHERE id = ?
        LIMIT 1`

	return s.db.QueryRowContext(ctx, query, session.ID).Scan(&session.CreatedAt)
}

func (s *SessionStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func (s *SessionStore) FindByID(ctx context.Context, id string) (*Session, error) {
	const query = `
        SELECT id, user_id, expires_at, created_at
        FROM sessions
        WHERE id = ?
        LIMIT 1`

	var session Session
	if err := s.db.QueryRowContext(ctx, query, id).Scan(
		&session.ID,
		&session.UserID,
		&session.ExpiresAt,
		&session.CreatedAt,
	); err != nil {
		return nil, err
	}

	return &session, nil
}
