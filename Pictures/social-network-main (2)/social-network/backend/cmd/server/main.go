package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dbpkg "social-network/backend/internal/db"
	handlers "social-network/backend/internal/http"
)

func main() {
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("failed to create data directory: %v", err)
	}

	dbPath := filepath.Join(dataDir, "app.db")
	database, err := dbpkg.OpenSQLite(dbpkg.SQLiteConfig{Path: dbPath})
	if err != nil {
		log.Fatalf("failed to open sqlite database: %v", err)
	}
	defer database.Close()

	migrationsPath := filepath.Join("internal", "migrations", "sqlite")
	if err := dbpkg.ApplySQLiteMigrations(database, migrationsPath); err != nil {
		log.Fatalf("failed to apply migrations: %v", err)
	}

	userStore := dbpkg.NewUserStore(database)
	sessionStore := dbpkg.NewSessionStore(database)
	followStore := dbpkg.NewFollowStore(database)
	authConfig := buildAuthConfig()
	authHandler := handlers.NewAuthHandler(userStore, sessionStore, authConfig)
	followHandler := handlers.NewFollowHandler(userStore, followStore, sessionStore, authConfig)

	//hook handler into router

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/register", authHandler.Register)
	mux.HandleFunc("/api/login", authHandler.Login)
	mux.HandleFunc("/api/logout", authHandler.Logout)
	mux.HandleFunc("/api/me", authHandler.Me)
	mux.HandleFunc("/api/follow", followHandler.Follow)
	mux.HandleFunc("/api/follow/decision", followHandler.Respond)
	mux.HandleFunc("/api/follow/pending", followHandler.PendingRequests)
	mux.HandleFunc("/api/followers", followHandler.AcceptedFollowers)
	mux.HandleFunc("/api/following", followHandler.AcceptedFollowing)

	addr := ":8080"
	log.Printf("backend server listening on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func buildAuthConfig() handlers.AuthConfig {
	cookieName := os.Getenv("SESSION_COOKIE_NAME")
	if cookieName == "" {
		cookieName = "session_id"
	}

	sessionTTL := 24 * time.Hour
	if ttlEnv := os.Getenv("SESSION_TTL_HOURS"); ttlEnv != "" {
		if hours, err := strconv.Atoi(ttlEnv); err == nil && hours > 0 {
			sessionTTL = time.Duration(hours) * time.Hour
		} else {
			log.Printf("invalid SESSION_TTL_HOURS value %q, defaulting to 24h", ttlEnv)
		}
	}

	cookieSecure := strings.EqualFold(os.Getenv("SESSION_COOKIE_SECURE"), "true")

	return handlers.AuthConfig{
		CookieName:   cookieName,
		SessionTTL:   sessionTTL,
		CookieSecure: cookieSecure,
		CookieDomain: os.Getenv("SESSION_COOKIE_DOMAIN"),
	}
}
