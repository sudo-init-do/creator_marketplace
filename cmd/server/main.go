package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"

	"github.com/sudo-init-do/creator_marketplace/internal/db"
)

func main() {
	// Load environment variables (only when running locally)
	_ = godotenv.Load()

	// Connect to Postgres
	db.Connect()

	// Initialize Echo
	e := echo.New()

	// Health check
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Creator Marketplace API is running smoothly!")
	})

	// TODO: add routes (auth, wallet, marketplace)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Server starting on :%s\n", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
