package db

import (
	"context"
	"database/sql"
	"time"

	"social-network/backend/internal/models"
)

type GroupMemberStore struct {
	db *sql.DB
}

func NewGroupMemberStore(db *sql.DB) *GroupMemberStore {
	return &GroupMemberStore{db: db}
}

func (s *GroupMemberStore) AddMember(ctx context.Context, member *models.GroupMember) error {
	now := time.Now().UTC()
	member.JoinedAt = now

	const query = `
		INSERT INTO group_members (group_id, user_id, role, joined_at)
		VALUES (?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query,
		member.GroupID,
		member.UserID,
		member.Role,
		member.JoinedAt,
	)

	return err
}

func (s *GroupMemberStore) RemoveMember(ctx context.Context, groupID, userID string) error {
	const query = `DELETE FROM group_members WHERE group_id = ? AND user_id = ?`
	_, err := s.db.ExecContext(ctx, query, groupID, userID)
	return err
}

func (s *GroupMemberStore) IsMember(ctx context.Context, groupID, userID string) (bool, error) {
	const query = `SELECT COUNT(*) FROM group_members WHERE group_id = ? AND user_id = ?`
	var count int
	err := s.db.QueryRowContext(ctx, query, groupID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *GroupMemberStore) GetMembers(ctx context.Context, groupID string) ([]models.GroupMember, error) {
	const query = `
		SELECT group_id, user_id, role, joined_at
		FROM group_members
		WHERE group_id = ?
		ORDER BY joined_at ASC`

	rows, err := s.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.GroupMember
	for rows.Next() {
		var m models.GroupMember
		if err := rows.Scan(&m.GroupID, &m.UserID, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}

	return members, rows.Err()
}