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

	// Create uploads directory
	uploadsDir := filepath.Join(dataDir, "uploads")
	if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		log.Fatalf("failed to create uploads directory: %v", err)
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

	// Initialize stores
	userStore := dbpkg.NewUserStore(database)
	sessionStore := dbpkg.NewSessionStore(database)
	followStore := dbpkg.NewFollowStore(database)
	postStore := dbpkg.NewPostStore(database)
	messageStore := dbpkg.NewMessageStore(database)
	groupStore := dbpkg.NewGroupStore(database)
	groupMemberStore := dbpkg.NewGroupMemberStore(database)
	groupMessageStore := dbpkg.NewGroupMessageStore(database)

	// Initialize handlers
	authConfig := buildAuthConfig()
	authHandler := handlers.NewAuthHandler(userStore, sessionStore, authConfig)
	followHandler := handlers.NewFollowHandler(userStore, followStore, sessionStore, authConfig)
	postHandler := handlers.NewPostHandler(postStore, sessionStore)
	uploadHandler := handlers.NewUploadHandler(uploadsDir, "/uploads/")
	messageHandler := handlers.NewMessageHandler(messageStore, sessionStore)
	groupHandler := handlers.NewGroupHandler(groupStore, sessionStore)
	groupMemberHandler := handlers.NewGroupMemberHandler(groupMemberStore, sessionStore)
	groupMessageHandler := handlers.NewGroupMessageHandler(groupMessageStore, groupMemberStore, sessionStore)

	// WebSocket setup (must be imported: "social-network/backend/internal/websocket")
	// Uncomment when websocket package is ready:
	// hub := websocket.NewHub(messageStore, groupMessageStore)
	// go hub.Run()
	// wsHandler := websocket.NewHandler(hub)

	// Setup router
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Auth routes
	mux.HandleFunc("/api/register", authHandler.Register)
	mux.HandleFunc("/api/login", authHandler.Login)
	mux.HandleFunc("/api/logout", authHandler.Logout)
	mux.HandleFunc("/api/me", authHandler.Me)

	// Follow routes
	mux.HandleFunc("/api/follow", followHandler.Follow)
	mux.HandleFunc("/api/follow/decision", followHandler.Respond)
	mux.HandleFunc("/api/follow/pending", followHandler.PendingRequests)
	mux.HandleFunc("/api/followers", followHandler.AcceptedFollowers)
	mux.HandleFunc("/api/following", followHandler.AcceptedFollowing)

	// Post routes
	mux.HandleFunc("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			postHandler.Create(w, r)
		case http.MethodPut:
			postHandler.Update(w, r)
		case http.MethodDelete:
			postHandler.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/feed", postHandler.Feed)
	mux.HandleFunc("/api/timeline", postHandler.Timeline)

	// Comment routes
	mux.HandleFunc("/api/comments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			postHandler.CreateComment(w, r)
		case http.MethodGet:
			postHandler.ListComments(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Upload route
	mux.HandleFunc("/api/upload", uploadHandler.Upload)

	// Serve uploaded files
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadsDir))))

	// Message routes
	mux.HandleFunc("/api/messages/history", messageHandler.GetHistory)

	// Group routes
	mux.HandleFunc("/api/groups", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			groupHandler.Create(w, r)
		case http.MethodGet:
			groupHandler.List(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/groups/join", groupMemberHandler.JoinGroup)
	mux.HandleFunc("/api/groups/leave", groupMemberHandler.LeaveGroup)
	mux.HandleFunc("/api/groups/messages", groupMessageHandler.GetGroupHistory)

	// WebSocket route (uncomment when ready to use)
	// mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
	// 	cookie, err := r.Cookie("session_id")
	// 	if err != nil {
	// 		http.Error(w, "unauthorized", http.StatusUnauthorized)
	// 		return
	// 	}
	// 	session, err := sessionStore.FindByID(r.Context(), cookie.Value)
	// 	if err != nil {
	// 		http.Error(w, "unauthorized", http.StatusUnauthorized)
	// 		return
	// 	}
	// 	userID := strconv.FormatInt(session.UserID, 10)
	// 	wsHandler.HandleWebsocket(w, r, userID)
	// })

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