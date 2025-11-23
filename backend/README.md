# OPGL Backend (Objective Power Gaming LOL)

Go backend server for the OPGL League of Legends performance analysis application.

## Features

- Riot Games API integration for fetching summoner and match data
- Player performance analysis engine
- Automated identification of improvement areas
- RESTful API for frontend consumption
- Embedded frontend serving

## Prerequisites

- Go 1.21 or higher
- Riot Games API key (get one at https://developer.riotgames.com/)

## Setup

1. Copy the example environment file:
```bash
cp .env.example .env
```

2. Add your Riot Games API key to `.env`:
```
RIOT_API_KEY=your_actual_api_key_here
```

3. Install dependencies:
```bash
go mod download
```

## Running the Server

```bash
go run main.go
```

The server will start on port 8080 (or the port specified in your `.env` file).

## API Endpoints

### Health Check
```
GET /health
```

### Get Summoner Information
```
GET /api/v1/summoner/{region}/{summonerName}
```

### Get Match History
```
GET /api/v1/matches/{region}/{puuid}
```

### Analyze Player Performance
```
GET /api/v1/analyze/{region}/{summonerName}
```

### Supported Regions
- na (North America)
- euw (Europe West)
- eune (Europe Nordic & East)
- kr (Korea)
- br (Brazil)
- jp (Japan)
- ru (Russia)
- oce (Oceania)
- tr (Turkey)
- lan (Latin America North)
- las (Latin America South)

## Building for Production

```bash
go build -o opgl-server
```

## Project Structure

```
opgl-backend/
├── main.go                    # Application entry point
├── internal/
│   ├── api/                   # HTTP handlers and routing
│   ├── config/                # Configuration management
│   ├── models/                # Data models
│   └── services/              # Business logic
│       ├── riot_service.go    # Riot API integration
│       └── analysis_service.go # Performance analysis
```
