package handlers

import (
	"encoding/json"
	"net/http"
	"social-network/backend/internal/db"
	"social-network/backend/internal/models"
	"strings"
)

type GroupMemberHandler struct {
	Members  *db.GroupMemberStore
	Sessions *db.SessionStore
}

func NewGroupMemberHandler(members *db.GroupMemberStore, sessions *db.SessionStore) *GroupMemberHandler {
	return &GroupMemberHandler{
		Members:  members,
		Sessions: sessions,
	}
}

func (h *GroupMemberHandler) JoinGroup(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract GroupID from URL or Query (assuming query for simplicity here: ?groupId=...)
	groupID := r.URL.Query().Get("groupId")
	if groupID == "" {
		http.Error(w, "group id required", http.StatusBadRequest)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Check if already member
	isMember, _ := h.Members.IsMember(r.Context(), groupID, userID)
	if isMember {
		http.Error(w, "already a member", http.StatusConflict)
		return
	}

	member := &models.GroupMember{
		GroupID: groupID,
		UserID:  userID,
		Role:    "member",
	}

	if err := h.Members.AddMember(r.Context(), member); err != nil {
		http.Error(w, "failed to join group", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "joined"})
}

func (h *GroupMemberHandler) LeaveGroup(w http.ResponseWriter, r *http.Request) {
    if enableCORS(w, r) {
		return
	}
    
    if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

    groupID := r.URL.Query().Get("groupId")
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

    if err := h.Members.RemoveMember(r.Context(), groupID, userID); err != nil {
        http.Error(w, "failed to leave group", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "left"})
}

func (h *GroupMemberHandler) getUserIDFromSession(r *http.Request) (string, error) {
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