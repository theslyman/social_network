package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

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
	sessionStore := handlers.NewSessionStore()
	authHandler := handlers.NewAuthHandler(userStore, sessionStore)

	//hook handler into router

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/register", authHandler.Register)
	mux.HandleFunc("/api/login", authHandler.Login)
	mux.HandleFunc("/api/logout", authHandler.Logout)
	mux.HandleFunc("/api/me", authHandler.Me)

	addr := ":8080"
	log.Printf("backend server listening on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
