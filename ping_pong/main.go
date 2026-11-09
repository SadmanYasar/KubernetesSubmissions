package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

var (
	db     *sql.DB
	dbMu   sync.RWMutex
	dbInit bool
)

func connectDB() {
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
		dbName = "postgres"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	log.Printf("Connecting to Postgres database at %s:%s (db=%s)...", dbHost, dbPort, dbName)

	for {
		database, err := sql.Open("postgres", connStr)
		if err == nil {
			err = database.Ping()
			if err == nil {
				createTableQuery := `
				CREATE TABLE IF NOT EXISTS pingpong (
					id INT PRIMARY KEY,
					counter INT NOT NULL
				);
				INSERT INTO pingpong (id, counter)
				VALUES (1, 0)
				ON CONFLICT (id) DO NOTHING;
				`
				if _, err = database.Exec(createTableQuery); err == nil {
					dbMu.Lock()
					db = database
					dbInit = true
					dbMu.Unlock()
					log.Println("Connected and initialized Postgres successfully!")
					return
				}
			}
		}
		log.Printf("Waiting for database connection: %v", err)
		time.Sleep(2 * time.Second)
	}
}

func isDBReady() bool {
	dbMu.RLock()
	defer dbMu.RUnlock()
	if !dbInit || db == nil {
		return false
	}
	return db.Ping() == nil
}

func getCounter() (int, error) {
	dbMu.RLock()
	defer dbMu.RUnlock()
	if db == nil {
		return 0, fmt.Errorf("database not connected")
	}
	var count int
	err := db.QueryRow("SELECT counter FROM pingpong WHERE id = 1").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func incrementCounter() (int, error) {
	dbMu.RLock()
	defer dbMu.RUnlock()
	if db == nil {
		return 0, fmt.Errorf("database not connected")
	}
	var newCount int
	err := db.QueryRow(`
		UPDATE pingpong
		SET counter = counter + 1
		WHERE id = 1
		RETURNING counter - 1
	`).Scan(&newCount)
	if err != nil {
		return 0, err
	}
	return newCount, nil
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	if isDBReady() {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	} else {
		http.Error(w, "Database not ready", http.StatusServiceUnavailable)
	}
}

func pingPongHandler(w http.ResponseWriter, r *http.Request) {
	currentVal, err := incrementCounter()
	if err != nil {
		log.Printf("Error incrementing counter: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "pong %d", currentVal)
}

func pingsHandler(w http.ResponseWriter, r *http.Request) {
	count, err := getCounter()
	if err != nil {
		log.Printf("Error getting counter: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "%d", count)
}

func main() {
	go connectDB()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/healthz", healthzHandler)
	http.HandleFunc("/pingpong", pingPongHandler)
	http.HandleFunc("/pings", pingsHandler)
	http.HandleFunc("/", pingPongHandler)

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
