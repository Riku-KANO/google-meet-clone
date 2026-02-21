package main

import (
	"database/sql"
	"fmt"
	"google-meeting-clone/servers/api/handler"
	"google-meeting-clone/servers/api/infra/db"
	"google-meeting-clone/servers/api/infra/livekit"
	"google-meeting-clone/servers/api/usecase"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://gmc_user:gmc_password@localhost:5432/gmc_db?sslmode=disable"
	}

	database, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	repo := db.NewPostgresMeetingRepository(database)

	// 開発用 LiveKit サーバーのトークン情報 (devkey / secret)
	liveKitAPIKey := os.Getenv("LIVEKIT_API_KEY")
	liveKitAPISecret := os.Getenv("LIVEKIT_API_SECRET")
	if liveKitAPIKey == "" {
		liveKitAPIKey = "devkey"
		liveKitAPISecret = "secret"
	}

	livekitClient := livekit.NewLiveKitClient(liveKitAPIKey, liveKitAPISecret)

	uc := usecase.NewMeetingUsecase(repo, livekitClient)
	h := handler.NewMeetingHandler(uc)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/meetings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.CreateMeeting(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/meetings/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// /api/meetings/{id}/join
		if len(path) > 14 && path[len(path)-5:] == "/join" {
			if r.Method == http.MethodPost {
				h.JoinMeeting(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// /api/meetings/{id}
		if r.Method == http.MethodGet {
			h.GetMeeting(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:4173", "http://127.0.0.1:5173", "http://127.0.0.1:4173"},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handlerWithCORS := c.Handler(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)

	log.Printf("Server starting on %s...", addr)
	if err := http.ListenAndServe(addr, handlerWithCORS); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
