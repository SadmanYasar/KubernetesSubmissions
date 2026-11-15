package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
)

// responseWriter wraps http.ResponseWriter to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs every request: method, path, status, duration, remote addr
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := newResponseWriter(w)
		next.ServeHTTP(rw, r)
		duration := time.Since(start)
		log.Printf("%s %s %d %s %s",
			r.Method,
			r.URL.Path,
			rw.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

var (
	db       *sql.DB
	nc       *nats.Conn
	isBroken bool
)

type TodoEvent struct {
	Event string `json:"event"`
	ID    int    `json:"id"`
	Text  string `json:"text"`
	Done  bool   `json:"done"`
}

func publishTodoEvent(event string, todo Todo) {
	if nc == nil {
		return
	}
	payload, err := json.Marshal(TodoEvent{
		Event: event,
		ID:    todo.ID,
		Text:  todo.Text,
		Done:  todo.Done,
	})
	if err != nil {
		log.Printf("Failed to marshal todo event: %v", err)
		return
	}
	if err := nc.Publish("todos", payload); err != nil {
		log.Printf("Failed to publish to NATS 'todos': %v", err)
	} else {
		log.Printf("Published to NATS 'todos': %s", string(payload))
	}
}

func initDB() (*sql.DB, error) {
	dbHost := os.Getenv("POSTGRES_HOST")
	if dbHost == "" {
		dbHost = "postgres-svc"
	}
	dbPort := os.Getenv("POSTGRES_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("POSTGRES_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPassword := os.Getenv("POSTGRES_PASSWORD")
	if dbPassword == "" {
		dbPassword = "postgrespassword"
	}
	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "todos"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	log.Printf("Connecting to Postgres database at %s:%s (db=%s)...", dbHost, dbPort, dbName)

	var database *sql.DB
	var err error

	// Retry connecting for up to 60 seconds to allow Postgres pod to start
	for attempts := 1; attempts <= 30; attempts++ {
		database, err = sql.Open("postgres", connStr)
		if err == nil {
			err = database.Ping()
			if err == nil {
				log.Println("Connected to Postgres successfully!")
				break
			}
		}
		log.Printf("Waiting for database connection (attempt %d/30): %v", attempts, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		text VARCHAR(140) NOT NULL,
		done BOOLEAN DEFAULT FALSE
	);
	ALTER TABLE todos ADD COLUMN IF NOT EXISTS done BOOLEAN DEFAULT FALSE;
	`
	_, err = database.Exec(createTableQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize table: %w", err)
	}

	// Seed default todos if table is empty
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM todos").Scan(&count); err == nil && count == 0 {
		initialTodos := []string{
			"Read DevOps with Kubernetes course materials",
			"Deploy app with local PersistentVolumes",
			"Share data between Ping-pong and Log-output",
		}
		for _, text := range initialTodos {
			_, _ = database.Exec("INSERT INTO todos (text) VALUES ($1)", text)
		}
		log.Println("Seeded initial todos into database.")
	}

	log.Println("Database table todos is ready.")
	return database, nil
}

func enableCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return true
	}
	return false
}

func todosHandler(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	// Handle /todos/<id> for PUT
	path := strings.TrimPrefix(r.URL.Path, "/todos")
	path = strings.TrimPrefix(path, "/")
	if path != "" {
		if r.Method == http.MethodPut {
			updateTodo(w, r, path)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getTodos(w, r)
	case http.MethodPost:
		createTodo(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

type UpdateTodoRequest struct {
	Done *bool `json:"done"`
}

func updateTodo(w http.ResponseWriter, r *http.Request, idStr string) {
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var doneVal bool = true // Default to true if not specified in body
	if len(body) > 0 {
		var req UpdateTodoRequest
		if err := json.Unmarshal(body, &req); err == nil && req.Done != nil {
			doneVal = *req.Done
		}
	}

	var updated Todo
	err = db.QueryRow("UPDATE todos SET done = $1 WHERE id = $2 RETURNING id, text, done", doneVal, id).Scan(&updated.ID, &updated.Text, &updated.Done)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Todo not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to update todo %d: %v", id, err)
		http.Error(w, "Failed to update todo", http.StatusInternalServerError)
		return
	}

	log.Printf("Updated todo [ID: %d] done=%v", updated.ID, updated.Done)
	publishTodoEvent("updated", updated)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

func getTodos(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, text, done FROM todos ORDER BY id ASC")
	if err != nil {
		log.Printf("Failed to query todos: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var result []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Text, &t.Done); err != nil {
			log.Printf("Failed to scan todo row: %v", err)
			continue
		}
		result = append(result, t)
	}

	if result == nil {
		result = []Todo{}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("Failed to encode todos: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

type CreateTodoRequest struct {
	Text string `json:"text"`
	Todo string `json:"todo"` // Fallback alias
}

func createTodo(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var text string
	var req CreateTodoRequest
	if err := json.Unmarshal(body, &req); err == nil {
		if req.Text != "" {
			text = req.Text
		} else if req.Todo != "" {
			text = req.Todo
		}
	} else {
		// Fallback to plain text if body is not JSON
		text = strings.TrimSpace(string(body))
	}

	text = strings.TrimSpace(text)
	if text == "" {
		http.Error(w, "Todo text cannot be empty", http.StatusBadRequest)
		return
	}

	if len(text) > 140 {
		log.Printf("REJECTED todo (too long, %d chars): %s", len(text), text)
		http.Error(w, "Todo text cannot exceed 140 characters", http.StatusBadRequest)
		return
	}

	var newTodo Todo
	err = db.QueryRow("INSERT INTO todos (text, done) VALUES ($1, FALSE) RETURNING id, text, done", text).Scan(&newTodo.ID, &newTodo.Text, &newTodo.Done)
	if err != nil {
		log.Printf("Failed to insert todo: %v", err)
		http.Error(w, "Failed to save todo to database", http.StatusInternalServerError)
		return
	}

	log.Printf("Created new todo in database: [ID: %d] %s", newTodo.ID, newTodo.Text)
	publishTodoEvent("created", newTodo)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTodo)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if isBroken {
		http.Error(w, "Service broken by user", http.StatusInternalServerError)
		return
	}
	if db == nil {
		http.Error(w, "Database not connected", http.StatusServiceUnavailable)
		return
	}
	if err := db.Ping(); err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func breakHandler(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}
	isBroken = true
	log.Println("App manually broken! /healthz will now fail with 500.")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("App is now broken. Probes will fail and Kubernetes will restart the pod."))
}

func main() {
	var err error
	db, err = initDB()
	if err != nil {
		log.Fatalf("Fatal: could not initialize database: %v", err)
	}
	defer db.Close()

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://my-nats.nats.svc.cluster.local:4222"
	}
	log.Printf("Connecting to NATS at %s...", natsURL)
	nc, err = nats.Connect(natsURL)
	if err != nil {
		log.Printf("Warning: could not connect to NATS (%v). Todo events will not be published.", err)
	} else {
		defer nc.Close()
		log.Println("Connected to NATS successfully!")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/todos", todosHandler)
	mux.HandleFunc("/todos/", todosHandler)
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/break", breakHandler)

	fmt.Printf("Todo-backend service started on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, loggingMiddleware(mux)))
}
