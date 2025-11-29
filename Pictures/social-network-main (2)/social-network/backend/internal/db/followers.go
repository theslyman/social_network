package db

import (
	"context"
	"database/sql"
	"time"

	"social-network/backend/internal/models"
)

type FollowStore struct {
	db *sql.DB
}

func NewFollowStore(db *sql.DB) *FollowStore {
	return &FollowStore{db: db}
}

func (s *FollowStore) Create(ctx context.Context, follow *models.Follow) error {
	const query = `
        INSERT INTO followers (follower_id, followed_id, status, requested_at, responded_at)
        VALUES (?, ?, ?, ?, ?)`

	var respondedAt interface{}
	if follow.RespondedAt != nil {
		respondedAt = follow.RespondedAt.UTC()
	}

	requestedAt := follow.RequestedAt
	if requestedAt.IsZero() {
		requestedAt = time.Now().UTC()
	}

	result, err := s.db.ExecContext(ctx, query,
		follow.FollowerID,
		follow.FollowedID,
		follow.Status,
		requestedAt,
		respondedAt,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	follow.ID = id
	follow.RequestedAt = requestedAt

	row := s.db.QueryRowContext(ctx, `SELECT updated_at FROM followers WHERE id = ?`, id)
	if err := row.Scan(&follow.UpdatedAt); err != nil {
		return err
	}

	return nil
}

func (s *FollowStore) UpdateStatus(ctx context.Context, id int64, status models.FollowStatus, respondedAt *time.Time) error {
	const query = `
        UPDATE followers
        SET status = ?, responded_at = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ?`

	var responded interface{}
	if respondedAt != nil {
		responded = respondedAt.UTC()
	}

	_, err := s.db.ExecContext(ctx, query, status, responded, id)
	return err
}

func (s *FollowStore) ListFollowers(ctx context.Context, userID int64, status models.FollowStatus) ([]models.Follow, error) {
	const query = `
        SELECT id, follower_id, followed_id, status, requested_at, responded_at, updated_at
        FROM followers
        WHERE followed_id = ? AND status = ?
        ORDER BY requested_at DESC`

	rows, err := s.db.QueryContext(ctx, query, userID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var follows []models.Follow
	for rows.Next() {
		var f models.Follow
		var responded sql.NullTime
		if err := rows.Scan(
			&f.ID,
			&f.FollowerID,
			&f.FollowedID,
			&f.Status,
			&f.RequestedAt,
			&responded,
			&f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if responded.Valid {
			value := responded.Time
			f.RespondedAt = &value
		}
		follows = append(follows, f)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return follows, nil
}

func (s *FollowStore) ListFollowing(ctx context.Context, userID int64, status models.FollowStatus) ([]models.Follow, error) {
	const query = `
        SELECT id, follower_id, followed_id, status, requested_at, responded_at, updated_at
        FROM followers
        WHERE follower_id = ? AND status = ?
        ORDER BY requested_at DESC`

	rows, err := s.db.QueryContext(ctx, query, userID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var follows []models.Follow
	for rows.Next() {
		var f models.Follow
		var responded sql.NullTime
		if err := rows.Scan(
			&f.ID,
			&f.FollowerID,
			&f.FollowedID,
			&f.Status,
			&f.RequestedAt,
			&responded,
			&f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if responded.Valid {
			value := responded.Time
			f.RespondedAt = &value
		}
		follows = append(follows, f)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return follows, nil
}

func (s *FollowStore) FindRelation(ctx context.Context, followerID, followedID int64) (*models.Follow, error) {
	const query = `
        SELECT id, follower_id, followed_id, status, requested_at, responded_at, updated_at
        FROM followers
        WHERE follower_id = ? AND followed_id = ?
        LIMIT 1`

	var follow models.Follow
	var responded sql.NullTime
	if err := s.db.QueryRowContext(ctx, query, followerID, followedID).Scan(
		&follow.ID,
		&follow.FollowerID,
		&follow.FollowedID,
		&follow.Status,
		&follow.RequestedAt,
		&responded,
		&follow.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if responded.Valid {
		value := responded.Time
		follow.RespondedAt = &value
	}

	return &follow, nil
}

func (s *FollowStore) FindByID(ctx context.Context, id int64) (*models.Follow, error) {
	const query = `
        SELECT id, follower_id, followed_id, status, requested_at, responded_at, updated_at
        FROM followers
        WHERE id = ?
        LIMIT 1`

	var follow models.Follow
	var responded sql.NullTime
	if err := s.db.QueryRowContext(ctx, query, id).Scan(
		&follow.ID,
		&follow.FollowerID,
		&follow.FollowedID,
		&follow.Status,
		&follow.RequestedAt,
		&responded,
		&follow.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if responded.Valid {
		value := responded.Time
		follow.RespondedAt = &value
	}

	return &follow, nil
}
