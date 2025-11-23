package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/nathannewyen/opgl-backend/internal/api"
	"github.com/nathannewyen/opgl-backend/internal/config"
)

//go:embed frontend/dist
var frontendFiles embed.FS

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration from environment variables or config file
	configuration := config.LoadConfig()

	// Initialize the API router
	router := api.NewRouter(configuration)

	// Serve embedded frontend files
	frontendFS, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		log.Fatal("Failed to load frontend files:", err)
	}

	// Serve static files from the embedded filesystem
	router.PathPrefix("/").Handler(http.FileServer(http.FS(frontendFS)))

	// Start the HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	serverAddress := fmt.Sprintf(":%s", port)
	log.Printf("OPGL Backend server starting on %s", serverAddress)

	if err := http.ListenAndServe(serverAddress, router); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
