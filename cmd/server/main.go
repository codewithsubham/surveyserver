package main

import (
	"fmt"
	"log"
	"os"
	"surveyserver/internal/database"
	"surveyserver/internal/domain/auth"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	fmt.Println("env: ", os.Getenv("DB_HOST"))
	_, err = database.InitDB()
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
	r := gin.Default()

	// Register auth routes
	auth.RegisterAuthRoutes(r)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run(":8080")
}
