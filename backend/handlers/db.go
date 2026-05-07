package handlers

import (
	"database/sql"
	"log"
	"sync"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

type RateLimiter struct {
	RequestTimeByNS []int64
	Mu sync.Mutex

}

type Visitors struct {
	IPs map[string]*RateLimiter
}

type App struct {
	DB       *sql.DB
	Visitors *Visitors
	Hub      *ClientsHub
	Mu       sync.RWMutex
}

// InitDB initializes DB and runs migrations
func InitDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./models/db/data.db")
	if err != nil {
		log.Fatal("failed to open database:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("cannot connect to database:", err)
	}

	runMigrations()

	log.Println("Database initialized successfully")
	return db
}

func runMigrations() {
	m, err := migrate.New(
		"file://models/db/migrations",
		"sqlite3://models/db/data.db",
	)
	if err != nil {
		log.Fatal("migration init error:", err)
	}

	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		log.Fatal("migration failed:", err)
	}

	log.Println("Migrations applied successfully")
}
