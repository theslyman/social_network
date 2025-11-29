package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"social-network/backend/internal/db"
	"social-network/backend/internal/models"
	"time"

	"github.com/google/uuid" // Assuming you use uuid for ID generation, or use crypto/rand like in auth
)

type GroupHandler struct {
	Groups   *db.GroupStore
	Sessions *db.SessionStore
}

func NewGroupHandler(groups *db.GroupStore, sessions *db.SessionStore) *GroupHandler {
	return &GroupHandler{
		Groups:   groups,
		Sessions: sessions,
	}
}

type CreateGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Authenticate
	user, err := h.getUserFromSession(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Parse Body
	var req CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "group name is required", http.StatusBadRequest)
		return
	}

	// 3. Create Group Model
	group := &models.Group{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		CreatorID:   user.ID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 4. Save to DB
	if err := h.Groups.Create(r.Context(), group); err != nil {
		http.Error(w, "failed to create group", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

func (h *GroupHandler) List(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groups, err := h.Groups.FindAll(r.Context())
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

// Helper to get user from session (reusing logic from AuthHandler)
func (h *GroupHandler) getUserFromSession(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie("session_id") // Should match AuthConfig
	if err != nil {
		return nil, err
	}
	
	// Assuming SessionStore has a method to get user directly or via session
	// This is a simplified call based on your structure
	session, err := h.Sessions.FindByID(r.Context(), cookie.Value)
	if err != nil {
		return nil, err
	}

    // You might need to fetch the full user here if session only has UserID
    // For now returning a dummy user struct with just ID for logic flow
	return &models.User{ID: session.UserID}, nil
}