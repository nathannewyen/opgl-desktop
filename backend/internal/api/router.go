package api

import (
	"github.com/gorilla/mux"
	"github.com/nathannewyen/opgl-backend/internal/config"
	"github.com/nathannewyen/opgl-backend/internal/services"
)

// NewRouter creates and configures the HTTP router with all API endpoints
func NewRouter(configuration *config.Config) *mux.Router {
	router := mux.NewRouter()

	// Initialize services with configuration
	riotService := services.NewRiotService(configuration.RiotAPIKey)
	analysisService := services.NewAnalysisService()

	// Initialize handlers with services
	handler := NewHandler(riotService, analysisService)

	// API routes
	apiRouter := router.PathPrefix("/api/v1").Subrouter()

	// Summoner endpoints
	apiRouter.HandleFunc("/summoner/{region}/{summonerName}", handler.GetSummoner).Methods("GET")

	// Match history endpoints
	apiRouter.HandleFunc("/matches/{region}/{puuid}", handler.GetMatchHistory).Methods("GET")

	// Analysis endpoints
	apiRouter.HandleFunc("/analyze/{region}/{summonerName}", handler.AnalyzePlayer).Methods("GET")

	// Health check endpoint
	router.HandleFunc("/health", handler.HealthCheck).Methods("GET")

	return router
}
