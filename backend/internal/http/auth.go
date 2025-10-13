package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "strings"

    "golang.org/x/crypto/bcrypt"

    "social-network/backend/internal/db"
    "social-network/backend/internal/models"
)

type AuthHandler struct {
    Users *db.UserStore
}

func NewAuthHandler(users *db.UserStore) *AuthHandler {
    return &AuthHandler{Users: users}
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
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid body", http.StatusBadRequest)
        return
    }

    email := strings.TrimSpace(strings.ToLower(req.Email))
    if email == "" || req.Password == "" || strings.TrimSpace(req.FirstName) == "" || strings.TrimSpace(req.LastName) == "" || strings.TrimSpace(req.DateOfBirth) == "" {
        http.Error(w, "missing required fields", http.StatusBadRequest)
        return
    }

    if len(req.Password) < 8 {
        http.Error(w, "password too short", http.StatusBadRequest)
        return
    }

    ctx := r.Context()

    if _, err := h.Users.FindByEmail(ctx, email); err == nil {
        http.Error(w, "email already registered", http.StatusConflict)
        return
    } else if err != sql.ErrNoRows {
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    privacy := "private"
    if req.ProfilePublic {
        privacy = "public"
    }

    user := &models.User{
        Email:          email,
        PasswordHash:   string(hash),
        FirstName:      strings.TrimSpace(req.FirstName),
        LastName:       strings.TrimSpace(req.LastName),
        Nickname:       cleanStringPtr(req.Nickname),
        About:          cleanStringPtr(req.About),
        AvatarURL:      cleanStringPtr(req.AvatarURL),
        DateOfBirth:    strings.TrimSpace(req.DateOfBirth),
        ProfilePrivacy: privacy,
    }

    if err := h.Users.Create(ctx, user); err != nil {
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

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
