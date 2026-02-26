package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

type RateLimiter struct {
	RequestTimeByNS []int64
}

type Visitors struct {
	IPs map[string]*RateLimiter
}

type App struct {
	DB       *sql.DB
	Visitors *Visitors
	Hub      *ClientsHub
}

// InitDB initializes the database connection and sets up the schema.
func InitDB() *sql.DB {
	var err error

	// Initialize the database connection
	DB, err := sql.Open("sqlite3", "./models/db/data.db")
	if err != nil {
		log.Fatal("failed to open database: ", err)
	}

	// Verify the database connection
	if err = DB.Ping(); err != nil {
		log.Fatal("cannot connect to database: ", err)
	}

	// Read and execute the database schema
	schemaPath := "./models/db/schema.sql"
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		log.Fatalf("failed to read schema file (%s): %v\n", schemaPath, err)
	}

	_, err = DB.Exec(string(schema))
	if err != nil {
		if err.Error() == "UNIQUE constraint failed: categories.category" {
			fmt.Printf("Database initialized and schema executed successfully.\n")
			return DB
		} else {
			log.Fatalf("Failed to execute schema: %v\n", err)
		}
	}

	fmt.Printf("Database initialized and schema executed successfully.\n")

	return DB
}
