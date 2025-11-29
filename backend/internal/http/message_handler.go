package handlers

import (
	"encoding/json"
	"net/http"
	"social-network/backend/internal/db"
)

type MessageHandler struct {
	Messages *db.MessageStore
	Sessions *db.SessionStore
}

func NewMessageHandler(messages *db.MessageStore, sessions *db.SessionStore) *MessageHandler {
	return &MessageHandler{
		Messages: messages,
		Sessions: sessions,
	}
}

// GetHistory retrieves messages between current user and a specific user
func (h *MessageHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	otherUserID := r.URL.Query().Get("userId")
	if otherUserID == "" {
		http.Error(w, "target user id required", http.StatusBadRequest)
		return
	}

	messages, err := h.Messages.GetConversation(r.Context(), userID, otherUserID)
	if err != nil {
		http.Error(w, "failed to fetch messages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func (h *MessageHandler) getUserIDFromSession(r *http.Request) (string, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return "", err
	}
	session, err := h.Sessions.FindByID(r.Context(), cookie.Value)
	if err != nil {
		return "", err
	}
	return session.UserID, nil
}