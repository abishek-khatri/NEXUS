
package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"NEXUS/storage"
)

// Server holds our database connection.
type server struct {
	db *sql.DB
}

// Converts Go data into a JSON HTTP response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Handles GET /health.
func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status": "ok",
	}

	writeJSON(w, http.StatusOK, response)
}

// Handles GET /tasks.
func (s *server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := storage.ListTasks(s.db)

	if err != nil {
		log.Println("Error loading tasks:", err)

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "could not load tasks",
		})

		return
	}

	writeJSON(w, http.StatusOK, tasks)
}

// Program starts here.
func main() {
	// Read database connection string.
	url := os.Getenv("DATABASE_URL")

	if url == "" {
		log.Println("DATABASE_URL is not set")
		return
	}

	// Connect to PostgreSQL.
	db, err := storage.OpenDB(url)

	if err != nil {
		log.Println("Database connection failed:", err)
		return
	}

	defer db.Close()

	// Create server.
	s := &server{
		db: db,
	}

	// Create router.
	mux := http.NewServeMux()

	// Register routes.
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /tasks", s.handleListTasks)

	// Start server.
	log.Println("Listening on http://127.0.0.1:8080")

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
