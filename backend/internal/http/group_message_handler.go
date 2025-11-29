package handlers

import (
	"encoding/json"
	"net/http"
	"social-network/backend/internal/db"
)

type GroupMessageHandler struct {
	GroupMessages *db.GroupMessageStore
	GroupMembers  *db.GroupMemberStore
	Sessions      *db.SessionStore
}

func NewGroupMessageHandler(msgs *db.GroupMessageStore, members *db.GroupMemberStore, sessions *db.SessionStore) *GroupMessageHandler {
	return &GroupMessageHandler{
		GroupMessages: msgs,
		GroupMembers:  members,
		Sessions:      sessions,
	}
}

func (h *GroupMessageHandler) GetGroupHistory(w http.ResponseWriter, r *http.Request) {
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

	groupID := r.URL.Query().Get("groupId")
	if groupID == "" {
		http.Error(w, "group id required", http.StatusBadRequest)
		return
	}

	// Security: Check if user is a member of the group before showing messages
	isMember, err := h.GroupMembers.IsMember(r.Context(), groupID, userID)
	if err != nil || !isMember {
		http.Error(w, "forbidden: not a group member", http.StatusForbidden)
		return
	}

	messages, err := h.GroupMessages.GetByGroupID(r.Context(), groupID)
	if err != nil {
		http.Error(w, "failed to fetch group messages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func (h *GroupMessageHandler) getUserIDFromSession(r *http.Request) (string, error) {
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