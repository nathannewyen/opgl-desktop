package api

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/nathannewyen/opgl-backend/internal/services"
)

// Handler contains all HTTP request handlers for the API
type Handler struct {
	// Service for interacting with Riot Games API
	riotService *services.RiotService
	// Service for analyzing player performance
	analysisService *services.AnalysisService
}

// NewHandler creates a new Handler with the provided services
func NewHandler(riotService *services.RiotService, analysisService *services.AnalysisService) *Handler {
	return &Handler{
		riotService:     riotService,
		analysisService: analysisService,
	}
}

// GetSummoner retrieves summoner information by name and region
func (h *Handler) GetSummoner(writer http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)
	region := vars["region"]
	summonerName := vars["summonerName"]

	summoner, err := h.riotService.GetSummonerByName(region, summonerName)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(summoner)
}

// GetMatchHistory retrieves recent matches for a player by PUUID
func (h *Handler) GetMatchHistory(writer http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)
	region := vars["region"]
	puuid := vars["puuid"]

	matches, err := h.riotService.GetMatchHistory(region, puuid, 20)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(matches)
}

// AnalyzePlayer performs complete analysis on a player's performance
func (h *Handler) AnalyzePlayer(writer http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)
	region := vars["region"]
	summonerName := vars["summonerName"]

	// First, get summoner information
	summoner, err := h.riotService.GetSummonerByName(region, summonerName)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get recent match history
	matches, err := h.riotService.GetMatchHistory(region, summoner.PUUID, 20)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	// Analyze the player's performance
	analysisResult := h.analysisService.AnalyzePlayer(summoner, matches)

	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(analysisResult)
}

// HealthCheck endpoint to verify the server is running
func (h *Handler) HealthCheck(writer http.ResponseWriter, request *http.Request) {
	response := map[string]string{
		"status": "healthy",
	}

	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(response)
}
