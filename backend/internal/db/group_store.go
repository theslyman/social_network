package db

import (
	"context"
	"database/sql"

	"social-network/backend/internal/models"
)

type GroupStore struct {
	db *sql.DB
}

func NewGroupStore(db *sql.DB) *GroupStore {
	return &GroupStore{db: db}
}

func (s *GroupStore) Create(ctx context.Context, group *models.Group) error {
	const query = `
		INSERT INTO groups (id, name, description, creator_id, avatar_url, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query,
		group.ID,
		group.Name,
		group.Description,
		group.CreatorID,
		group.AvatarURL,
		group.CreatedAt,
		group.UpdatedAt,
	)

	return err
}

func (s *GroupStore) FindAll(ctx context.Context) ([]models.Group, error) {
	const query = `
		SELECT id, name, description, creator_id, avatar_url, created_at, updated_at
		FROM groups
		ORDER BY created_at DESC`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var g models.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.CreatorID, &g.AvatarURL, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}

	return groups, rows.Err()
}

func (s *GroupStore) FindByID(ctx context.Context, id string) (*models.Group, error) {
	const query = `
		SELECT id, name, description, creator_id, avatar_url, created_at, updated_at
		FROM groups
		WHERE id = ?
		LIMIT 1`

	var group models.Group
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&group.ID,
		&group.Name,
		&group.Description,
		&group.CreatorID,
		&group.AvatarURL,
		&group.CreatedAt,
		&group.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &group, nil
}