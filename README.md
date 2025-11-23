# OPGL Desktop (Objective Power Gaming LOL)

A macOS desktop application for League of Legends performance analysis and improvement recommendations.

## Overview

OPGL Desktop helps League of Legends players improve their gameplay by analyzing their match history, identifying weaknesses, and providing actionable recommendations. The application integrates with the Riot Games API to fetch real-time player data and uses sophisticated analysis algorithms to generate personalized insights.

## Architecture

This is a monorepo containing:

- **Backend**: Go server that handles Riot API integration and analysis engine
- **Frontend**: React TypeScript UI for displaying analytics and recommendations
- **Desktop App**: macOS application packaging

## Project Structure

```
opgl-desktop/
├── backend/           # Go backend server
│   ├── internal/      # Internal packages (API, models, services)
│   ├── main.go        # Application entry point
│   ├── go.mod         # Go dependencies
│   └── README.md      # Backend-specific documentation
├── frontend/          # React TypeScript frontend
│   ├── src/           # Source code
│   ├── public/        # Static assets
│   └── README.md      # Frontend-specific documentation
├── docs/              # Project documentation
├── scripts/           # Build and deployment scripts
└── README.md          # This file
```

## Features

- Real-time summoner lookup and match history retrieval
- Automated performance analysis across multiple metrics
- Identification of improvement areas (CS, vision, deaths, damage)
- Champion-specific recommendations
- Support for all major League of Legends regions
- Clean, intuitive desktop interface

## Prerequisites

### Backend
- Go 1.21 or higher
- Riot Games API key ([get one here](https://developer.riotgames.com/))

### Frontend
- Node.js 18+ and npm/yarn
- Modern web browser

### Desktop Packaging
- macOS 12+ for development
- Electron or Tauri (TBD)

## Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/opgl-desktop.git
cd opgl-desktop
```

### 2. Set Up Backend

```bash
cd backend
cp .env.example .env
# Add your Riot API key to .env
go mod download
go run main.go
```

The backend server will start on `http://localhost:8080`

### 3. Set Up Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend will start on `http://localhost:5173`

### 4. Access the Application

Open your browser to `http://localhost:5173` to use the web version, or follow the packaging instructions below for the desktop app.

## Development

### Backend Development

See [backend/README.md](backend/README.md) for detailed backend documentation including:
- API endpoints
- Project structure
- Development guidelines

### Frontend Development

See [frontend/README.md](frontend/README.md) for detailed frontend documentation including:
- Component structure
- State management
- UI/UX guidelines

## Building for Production

### Backend

```bash
cd backend
go build -o ../build/opgl-server
```

### Frontend

```bash
cd frontend
npm run build
```

### macOS Desktop App

```bash
# Instructions coming soon
./scripts/build-macos.sh
```

## API Documentation

### Supported Regions
- `na` - North America
- `euw` - Europe West
- `eune` - Europe Nordic & East
- `kr` - Korea
- `br` - Brazil
- `jp` - Japan
- `ru` - Russia
- `oce` - Oceania
- `tr` - Turkey
- `lan` - Latin America North
- `las` - Latin America South

### Key Endpoints

- `GET /health` - Health check
- `GET /api/v1/summoner/{region}/{summonerName}` - Get summoner info
- `GET /api/v1/matches/{region}/{puuid}` - Get match history
- `GET /api/v1/analyze/{region}/{summonerName}` - Analyze player performance

## Contributing

1. Create a feature branch from `main`
2. Make your changes
3. Write tests for new functionality
4. Submit a pull request

## License

MIT License - see LICENSE file for details

## Acknowledgments

- Riot Games for the League of Legends API
- The League of Legends community

## Support

For issues, questions, or contributions, please open an issue on GitHub.
