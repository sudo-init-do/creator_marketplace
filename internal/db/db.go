package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func Connect() *sql.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	var db *sql.DB
	var err error

	// retry loop: try 10 times with 3s interval
	for i := 1; i <= 10; i++ {
		db, err = sql.Open("postgres", psqlInfo)
		if err == nil {
			err = db.Ping()
		}

		if err == nil {
			log.Println("Connected to Postgres!")
			return db
		}

		log.Printf("⏳ Attempt %d: Database not ready (%v). Retrying in 3s...", i, err)
		time.Sleep(3 * time.Second)
	}

	log.Fatalf("Could not connect to database after 10 attempts: %v", err)
	return nil
}
