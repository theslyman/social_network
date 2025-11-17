package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"social-network/backend/internal/db"
	"social-network/backend/internal/models"
)

type FollowHandler struct {
	Users    *db.UserStore
	Follows  *db.FollowStore
	Sessions *db.SessionStore
	Config   AuthConfig
}

func NewFollowHandler(users *db.UserStore, follows *db.FollowStore, sessions *db.SessionStore, cfg AuthConfig) *FollowHandler {
	return &FollowHandler{
		Users:    users,
		Follows:  follows,
		Sessions: sessions,
		Config:   cfg,
	}
}

type FollowRequestPayload struct {
	TargetUserID int64 `json:"targetUserId"`
}

type FollowDecisionPayload struct {
	FollowID int64  `json:"followId"`
	Action   string `json:"action"`
}

func (h *FollowHandler) Follow(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if enableCORS(w, r) {
		return
	}

	var payload FollowRequestPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if payload.TargetUserID <= 0 {
		http.Error(w, "invalid target user", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	currentUser, err := h.resolveAuthenticatedUser(ctx, r)
	if err != nil {
		if errors.Is(err, errNotAuthenticated) {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	if currentUser.ID == payload.TargetUserID {
		http.Error(w, "cannot follow yourself", http.StatusBadRequest)
		return
	}

	targetUser, err := h.Users.FindByID(ctx, payload.TargetUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	if existing, err := h.Follows.FindRelation(ctx, currentUser.ID, payload.TargetUserID); err == nil {
		switch existing.Status {
		case models.FollowStatusAccepted:
			http.Error(w, "already following user", http.StatusConflict)
			return
		case models.FollowStatusPending:
			http.Error(w, "follow request already pending", http.StatusConflict)
			return
		default:
			// allow re-request for declined/blocked by continuing
		}
	} else if err != sql.ErrNoRows {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	follow := &models.Follow{
		FollowerID: currentUser.ID,
		FollowedID: payload.TargetUserID,
		Status:     models.FollowStatusPending,
	}

	now := time.Now().UTC()
	if targetUser.ProfilePrivacy == "public" {
		follow.Status = models.FollowStatusAccepted
		follow.RespondedAt = &now
	} else {
		follow.Status = models.FollowStatusPending
	}

	if err := h.Follows.Create(ctx, follow); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":           follow.ID,
		"status":       follow.Status,
		"followerId":   follow.FollowerID,
		"followedId":   follow.FollowedID,
		"requestedAt":  follow.RequestedAt,
		"respondedAt":  follow.RespondedAt,
		"profileState": targetUser.ProfilePrivacy,
	})
}

func (h *FollowHandler) Respond(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if enableCORS(w, r) {
		return
	}

	var payload FollowDecisionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if payload.FollowID <= 0 {
		http.Error(w, "invalid follow id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	currentUser, err := h.resolveAuthenticatedUser(ctx, r)
	if err != nil {
		if errors.Is(err, errNotAuthenticated) {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	request, err := h.Follows.FindByID(ctx, payload.FollowID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "follow request not found", http.StatusNotFound)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	if request.FollowedID != currentUser.ID {
		http.Error(w, "not authorized to modify this request", http.StatusForbidden)
		return
	}

	if request.Status != models.FollowStatusPending {
		http.Error(w, "request already handled", http.StatusConflict)
		return
	}

	var newStatus models.FollowStatus
	switch strings.ToLower(payload.Action) {
	case "accept":
		newStatus = models.FollowStatusAccepted
	case "decline":
		newStatus = models.FollowStatusDeclined
	default:
		http.Error(w, "action must be accept or decline", http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	if err := h.Follows.UpdateStatus(ctx, request.ID, newStatus, &now); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	request.Status = newStatus
	request.RespondedAt = &now

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          request.ID,
		"status":      request.Status,
		"followerId":  request.FollowerID,
		"followedId":  request.FollowedID,
		"requestedAt": request.RequestedAt,
		"respondedAt": request.RespondedAt,
	})
}

func (h *FollowHandler) PendingRequests(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if enableCORS(w, r) {
		return
	}

	ctx := r.Context()

	currentUser, err := h.resolveAuthenticatedUser(ctx, r)
	if err != nil {
		if errors.Is(err, errNotAuthenticated) {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	pending, err := h.Follows.ListFollowers(ctx, currentUser.ID, models.FollowStatusPending)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	type pendingResponse struct {
		ID          int64     `json:"id"`
		FollowerID  int64     `json:"followerId"`
		FollowedID  int64     `json:"followedId"`
		RequestedAt time.Time `json:"requestedAt"`
	}

	result := make([]pendingResponse, 0, len(pending))
	for _, req := range pending {
		result = append(result, pendingResponse{
			ID:          req.ID,
			FollowerID:  req.FollowerID,
			FollowedID:  req.FollowedID,
			RequestedAt: req.RequestedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *FollowHandler) AcceptedFollowers(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if enableCORS(w, r) {
		return
	}

	ctx := r.Context()

	currentUser, err := h.resolveAuthenticatedUser(ctx, r)
	if err != nil {
		if errors.Is(err, errNotAuthenticated) {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	records, err := h.Follows.ListFollowers(ctx, currentUser.ID, models.FollowStatusAccepted)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	type followerResponse struct {
		FollowerID int64     `json:"followerId"`
		Since      time.Time `json:"since"`
	}

	result := make([]followerResponse, 0, len(records))
	for _, rec := range records {
		result = append(result, followerResponse{
			FollowerID: rec.FollowerID,
			Since:      rec.RequestedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *FollowHandler) AcceptedFollowing(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if enableCORS(w, r) {
		return
	}

	ctx := r.Context()

	currentUser, err := h.resolveAuthenticatedUser(ctx, r)
	if err != nil {
		if errors.Is(err, errNotAuthenticated) {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	records, err := h.Follows.ListFollowing(ctx, currentUser.ID, models.FollowStatusAccepted)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	type followingResponse struct {
		FollowedID int64     `json:"followedId"`
		Since      time.Time `json:"since"`
	}

	result := make([]followingResponse, 0, len(records))
	for _, rec := range records {
		result = append(result, followingResponse{
			FollowedID: rec.FollowedID,
			Since:      rec.RequestedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

var errNotAuthenticated = errors.New("not authenticated")

func (h *FollowHandler) resolveAuthenticatedUser(ctx context.Context, r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie(h.Config.CookieName)
	if err != nil {
		return nil, errNotAuthenticated
	}

	session, err := h.Sessions.FindByID(ctx, cookie.Value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errNotAuthenticated
		}
		return nil, err
	}

	if time.Now().UTC().After(session.ExpiresAt) {
		_ = h.Sessions.Delete(ctx, session.ID)
		return nil, errNotAuthenticated
	}

	user, err := h.Users.FindByID(ctx, session.UserID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errNotAuthenticated
		}
		return nil, err
	}

	return user, nil
}
