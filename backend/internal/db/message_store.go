package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/gofrs/uuid"
	"social-network/backend/internal/models"
)

type MessageStore struct {
	db *sql.DB
}

func NewMessageStore(db *sql.DB) *MessageStore {
	return &MessageStore{db: db}
}

func (s *MessageStore) Create(ctx context.Context, message *models.Message) error {
	id, _ := uuid.NewV4()
	now := time.Now().UTC().Format(time.RFC3339)

	const query = `
		INSERT INTO messages (id, sender_id, receiver_id, content, created_at)
		VALUES (?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query,
		id.String(),
		message.SenderID,
		message.ReceiverID,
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

func (s *MessageStore) GetConversation(ctx context.Context, userID1, userID2 string) ([]models.Message, error) {
	const query = `
		SELECT id, sender_id, receiver_id, content, created_at
		FROM messages
		WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
		ORDER BY created_at ASC`

	rows, err := s.db.QueryContext(ctx, query, userID1, userID2, userID2, userID1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}