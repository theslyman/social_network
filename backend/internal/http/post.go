package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	dbpkg "social-network/backend/internal/db"
)

type PostHandler struct {
	postStore    *dbpkg.PostStore
	sessionStore *dbpkg.SessionStore
}

func NewPostHandler(postStore *dbpkg.PostStore, sessionStore *dbpkg.SessionStore) *PostHandler {
	return &PostHandler{
		postStore:    postStore,
		sessionStore: sessionStore,
	}
}

// Helper function to get user ID from session
func (h *PostHandler) getUserIDFromSession(r *http.Request) (string, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return "", err
	}
	
	session, err := h.sessionStore.FindByID(r.Context(), cookie.Value)
	if err != nil {
		return "", err
	}
	
	// Convert int64 to string for compatibility with post_store
	return strconv.FormatInt(session.UserID, 10), nil
}

type createPostReq struct {
	Content          string   `json:"content"`
	Attachment       string   `json:"attachment"`
	Privacy          string   `json:"privacy"`
	AllowedViewerIDs []string `json:"allowed_viewer_ids,omitempty"`
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req createPostReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad payload", http.StatusBadRequest)
		return
	}

	post, err := h.postStore.CreatePost(userID, req.Content, req.Attachment, req.Privacy, req.AllowedViewerIDs)
	if err != nil {
		http.Error(w, "create post: "+err.Error(), http.StatusBadRequest)
		return
	}
	jsonResponse(w, post)
}

type updatePostReq struct {
	PostID           string   `json:"post_id"`
	Content          string   `json:"content"`
	Attachment       string   `json:"attachment"`
	Privacy          string   `json:"privacy"`
	AllowedViewerIDs []string `json:"allowed_viewer_ids,omitempty"`
}

func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	postID := r.URL.Query().Get("post_id")

	var req updatePostReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad payload", http.StatusBadRequest)
		return
	}
	if postID == "" {
		postID = req.PostID
	}
	if postID == "" {
		http.Error(w, "missing post_id", http.StatusBadRequest)
		return
	}

	post, err := h.postStore.UpdatePost(userID, postID, req.Content, req.Attachment, req.Privacy, req.AllowedViewerIDs)
	if err != nil {
		http.Error(w, "update post: "+err.Error(), http.StatusBadRequest)
		return
	}
	jsonResponse(w, post)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "missing post_id", http.StatusBadRequest)
		return
	}

	if err := h.postStore.DeletePost(userID, postID); err != nil {
		http.Error(w, "delete post: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PostHandler) Feed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	limit, offset := getLimitOffset(r, 20)
	posts, err := h.postStore.GetFeed(userID, limit, offset)
	if err != nil {
		http.Error(w, "feed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, posts)
}

func (h *PostHandler) Timeline(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	profileUserID := r.URL.Query().Get("user_id")
	if profileUserID == "" {
		http.Error(w, "missing user_id", http.StatusBadRequest)
		return
	}

	limit, offset := getLimitOffset(r, 20)
	posts, err := h.postStore.GetUserTimeline(userID, profileUserID, limit, offset)
	if err != nil {
		http.Error(w, "timeline: "+err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, posts)
}

type createCommentReq struct {
	PostID     string `json:"postId,omitempty"`
	Content    string `json:"content"`
	Attachment string `json:"attachment"`
}

func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := h.getUserIDFromSession(r)
	if err != nil || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	postID := r.URL.Query().Get("post_id")
	var req createCommentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad payload", http.StatusBadRequest)
		return
	}
	if postID == "" {
		postID = req.PostID
	}
	if postID == "" {
		http.Error(w, "missing post_id", http.StatusBadRequest)
		return
	}

	c, err := h.postStore.CreateComment(userID, postID, req.Content, req.Attachment)
	if err != nil {
		http.Error(w, "create comment: "+err.Error(), http.StatusBadRequest)
		return
	}
	jsonResponse(w, c)
}

func (h *PostHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "missing post_id", http.StatusBadRequest)
		return
	}

	limit, offset := getLimitOffset(r, 50)
	cs, err := h.postStore.GetComments(postID, limit, offset)
	if err != nil {
		http.Error(w, "comments: "+err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, cs)
}

func getLimitOffset(r *http.Request, defLimit int) (int, int) {
	limit := defLimit
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	return limit, offset
}

func jsonResponse(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}