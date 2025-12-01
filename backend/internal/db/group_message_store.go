package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/gofrs/uuid"
	"social-network/backend/internal/models"
)

type GroupMessageStore struct {
	db *sql.DB
}

func NewGroupMessageStore(db *sql.DB) *GroupMessageStore {
	return &GroupMessageStore{db: db}
}

func (s *GroupMessageStore) Create(ctx context.Context, message *models.GroupMessage) error {
	id, _ := uuid.NewV4()
	now := time.Now().UTC()

	const query = `
		INSERT INTO group_messages (id, group_id, sender_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query,
		id.String(),
		message.GroupID,
		message.SenderID,
		message.Content,
		now,
	)

	if err != nil {
		return err
	}

	message.ID = id.String()
	message.CreatedAt = now

	return nil
}

func (s *GroupMessageStore) GetByGroupID(ctx context.Context, groupID string) ([]models.GroupMessage, error) {
	const query = `
		SELECT id, group_id, sender_id, content, created_at
		FROM group_messages
		WHERE group_id = ?
		ORDER BY created_at ASC`

	rows, err := s.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.GroupMessage
	for rows.Next() {
		var msg models.GroupMessage
		if err := rows.Scan(&msg.ID, &msg.GroupID, &msg.SenderID, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}