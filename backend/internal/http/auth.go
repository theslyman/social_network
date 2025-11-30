package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"social-network/backend/internal/db"
	"social-network/backend/internal/models"
)

func GenerateSessionID() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// sets headers
func enableCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Credentials", "true")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}

	return false
}

type AuthHandler struct {
	Users    *db.UserStore
	Sessions *db.SessionStore
	Config   AuthConfig
}

type AuthConfig struct {
	CookieName   string
	SessionTTL   time.Duration
	CookieSecure bool
	CookieDomain string
}

func NewAuthHandler(users *db.UserStore, sessions *db.SessionStore, cfg AuthConfig) *AuthHandler {
	if cfg.CookieName == "" {
		cfg.CookieName = "session_id"
	}
	if cfg.SessionTTL == 0 {
		cfg.SessionTTL = 24 * time.Hour
	}

	return &AuthHandler{
		Users:    users,
		Sessions: sessions,
		Config:   cfg,
	}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email         string  `json:"email"`
	Password      string  `json:"password"`
	FirstName     string  `json:"firstName"`
	LastName      string  `json:"lastName"`
	Nickname      *string `json:"nickname"`
	About         *string `json:"about"`
	AvatarURL     *string `json:"avatarUrl"`
	DateOfBirth   string  `json:"dateOfBirth"`
	ProfilePublic bool    `json:"profilePublic"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	//check http method
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if enableCORS(w, r) {
		return
	}

	//decode json into struct
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	//validates fields
	email := strings.TrimSpace(strings.ToLower(req.Email))
	firstName := strings.TrimSpace(req.FirstName)
	lastName := strings.TrimSpace(req.LastName)
	dobInput := strings.TrimSpace(req.DateOfBirth)

	if email == "" || req.Password == "" || firstName == "" || lastName == "" || dobInput == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		http.Error(w, "password too short", http.StatusBadRequest)
		return
	}

	dob, err := time.Parse("2006-01-02", dobInput)
	if err != nil {
		http.Error(w, "invalid date of birth", http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	if dob.After(now) {
		http.Error(w, "date of birth cannot be in the future", http.StatusBadRequest)
		return
	}

	const minAge = 13
	minBirthdate := now.AddDate(-minAge, 0, 0)
	if dob.After(minBirthdate) {
		http.Error(w, fmt.Sprintf("must be at least %d years old to register", minAge), http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	//queries the database
	if _, err := h.Users.FindByEmail(ctx, email); err == nil {
		http.Error(w, "email already registered", http.StatusConflict)
		return
	} else if err != sql.ErrNoRows {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	//hashes password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	privacy := "private"
	if req.ProfilePublic {
		privacy = "public"
	}

	//builds models.User
	user := &models.User{
		Email:          email,
		PasswordHash:   string(hash),
		FirstName:      firstName,
		LastName:       lastName,
		Nickname:       cleanStringPtr(req.Nickname),
		About:          cleanStringPtr(req.About),
		AvatarURL:      cleanStringPtr(req.AvatarURL),
		DateOfBirth:    dob.Format("2006-01-02"),
		ProfilePrivacy: privacy,
	}

	if err := h.Users.Create(ctx, user); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	//returns json
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":             user.ID,
		"email":          user.Email,
		"firstName":      user.FirstName,
		"lastName":       user.LastName,
		"nickname":       user.Nickname,
		"about":          user.About,
		"avatarUrl":      user.AvatarURL,
		"dateOfBirth":    user.DateOfBirth,
		"profilePrivacy": user.ProfilePrivacy,
		"createdAt":      user.CreatedAt,
		"updatedAt":      user.UpdatedAt,
	})
}

func cleanStringPtr(src *string) *string {
	if src == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*src)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	// reject non post requests
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//json decoding block, reject bad josn
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	//validate inputs
	email := strings.TrimSpace(strings.ToLower(req.Email))
	password := strings.TrimSpace(req.Password)
	if email == "" || password == "" {
		http.Error(w, "null creds", http.StatusBadRequest)
		return
	}

	//fetch user by email

	ctx := r.Context()

	user, err := h.Users.FindByEmail(ctx, email)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "missing creds", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	// add the bcrypt password check = request mathcin stored hash

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		http.Error(w, "password mismatch", http.StatusUnauthorized)
		return
	}

	//mint session id , save it and send the cookie

	sessionID, err := generateSessionID()
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().UTC().Add(h.Config.SessionTTL)
	if err := h.Sessions.Create(ctx, &db.Session{
		ID:        sessionID,
		UserID:    user.ID,
		ExpiresAt: expiresAt,
	}); err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	log.Printf("session created for user %d (%s)", user.ID, sessionID)

	//setcookie last 24 hours
	h.setSessionCookie(w, sessionID, expiresAt)

	//the final response if success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":             user.ID,
		"email":          user.Email,
		"firstName":      user.FirstName,
		"lastName":       user.LastName,
		"profilePrivacy": user.ProfilePrivacy,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie(h.Config.CookieName)
	if err != nil {
		http.Error(w, "no active session", http.StatusUnauthorized)
		return
	}

	ctx := r.Context()
	if err := h.Sessions.Delete(ctx, cookie.Value); err != nil {
		log.Printf("failed to delete session %s: %v", cookie.Value, err)
	}

	h.clearSessionCookie(w)

	w.WriteHeader(http.StatusNoContent)
}

// user from db using id we pulled from session, as when we set , we set with user id
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	//requests to pick up headers
	if enableCORS(w, r) {
		return
	}

	cookie, err := r.Cookie(h.Config.CookieName)
	if err != nil {
		http.Error(w, "not authenticated", http.StatusUnauthorized)
		return
	}

	ctx := r.Context()

	session, err := h.Sessions.FindByID(ctx, cookie.Value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.clearSessionCookie(w)
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	if time.Now().UTC().After(session.ExpiresAt) {
		if err := h.Sessions.Delete(ctx, session.ID); err != nil {
			log.Printf("failed to delete expired session %s: %v", session.ID, err)
		}
		h.clearSessionCookie(w)
		http.Error(w, "not authenticated", http.StatusUnauthorized)
		return
	}

	user, err := h.Users.FindByID(ctx, session.UserID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "not authenticated", http.StatusUnauthorized)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":             user.ID,
		"email":          user.Email,
		"firstName":      user.FirstName,
		"lastName":       user.LastName,
		"nickname":       user.Nickname,
		"about":          user.About,
		"avatarUrl":      user.AvatarURL,
		"dateOfBirth":    user.DateOfBirth,
		"profilePrivacy": user.ProfilePrivacy,
		"createdAt":      user.CreatedAt,
		"updatedAt":      user.UpdatedAt,
	})

}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, sessionID string, expiresAt time.Time) {
	cookie := &http.Cookie{
		Name:     h.Config.CookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.Config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
	}

	if h.Config.CookieDomain != "" {
		cookie.Domain = h.Config.CookieDomain
	}

	http.SetCookie(w, cookie)
}

func (h *AuthHandler) clearSessionCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     h.Config.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.Config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	}

	if h.Config.CookieDomain != "" {
		cookie.Domain = h.Config.CookieDomain
	}

	http.SetCookie(w, cookie)
}
