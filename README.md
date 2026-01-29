# Weather Fetcher

A production-grade weather data fetching service built with Go. This service retrieves real-time weather information from OpenWeatherMap API, stores it in SQLite, and exposes it through a clean REST API.

## Features

- **Real-time Weather Data**: Fetch current weather by city name or coordinates
- **Persistent Storage**: SQLite database for historical weather data
- **Clean REST API**: Well-structured HTTP endpoints with proper error handling
- **Production-Ready**: Structured logging, graceful shutdown, retry logic, and configurable timeouts
- **Clean Architecture**: Clear separation of concerns across layers

## Prerequisites

- Go 1.25 or later
- OpenWeatherMap API key (free tier available at https://openweathermap.org/api)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd "Weather Fetcher"
```

2. Install dependencies:
```bash
go mod download
```

3. Create your environment configuration:
```bash
cp .env.example .env
```

4. Edit `.env` and add your OpenWeatherMap API key:
```bash
WEATHER_API_KEY=your_actual_api_key_here
```

## Configuration

The application is configured through environment variables:

### Required Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `WEATHER_API_KEY` | OpenWeatherMap API key | `abc123def456` |

### Optional Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `WEATHER_API_BASE_URL` | Weather API base URL | `https://api.openweathermap.org/data/2.5` |
| `WEATHER_API_TIMEOUT` | API request timeout | `10s` |
| `WEATHER_API_MAX_RETRIES` | Maximum retry attempts | `3` |
| `WEATHER_API_RETRY_DELAY` | Delay between retries | `1s` |
| `WEATHER_FETCH_INTERVAL` | Periodic fetch interval | `5m` |
| `WEATHER_DEFAULT_CITY` | Default city for fetching | _(empty)_ |
| `SERVER_PORT` | HTTP server port | `8080` |
| `SERVER_READ_TIMEOUT` | Server read timeout | `10s` |
| `SERVER_WRITE_TIMEOUT` | Server write timeout | `10s` |
| `SERVER_SHUTDOWN_TIMEOUT` | Graceful shutdown timeout | `30s` |
| `DATABASE_PATH` | SQLite database file path | `./data/weather.db` |

## Running the Application

### Using Environment Variables

```bash
export WEATHER_API_KEY=your_api_key_here
go run cmd/app/main.go
```

### Using .env File with a Shell

```bash
export $(cat .env | xargs) && go run cmd/app/main.go
```

### Building and Running

```bash
go build -o weather-fetcher cmd/app/main.go
export WEATHER_API_KEY=your_api_key_here
./weather-fetcher
```

The service will start on `http://localhost:8080` (or the configured port).

## API Endpoints

### Health Check

**GET** `/health`

Check service health status.

**Example:**
```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "ok",
  "service": "weather-fetcher"
}
```

---

### Get Current Weather

**GET** `/api/v1/weather`

Fetch current weather data from the external API.

**Query Parameters:**
- `city` (string): City name (e.g., "Lisbon", "New York")
- `lat` (float): Latitude (alternative to city)
- `lon` (float): Longitude (alternative to city)

**Examples:**

```bash
# By city name
curl "http://localhost:8080/api/v1/weather?city=Lisbon"

# By coordinates
curl "http://localhost:8080/api/v1/weather?lat=38.7223&lon=-9.1393"
```

**Response:**
```json
{
  "id": 1,
  "city": "Lisbon",
  "country": "PT",
  "latitude": 38.7223,
  "longitude": -9.1393,
  "temperature": 18.5,
  "feels_like": 17.8,
  "temp_min": 16.0,
  "temp_max": 20.0,
  "pressure": 1013,
  "humidity": 72,
  "description": "clear sky",
  "wind_speed": 3.5,
  "cloudiness": 10,
  "fetched_at": "2026-01-29T10:30:00Z"
}
```

---

### Get Latest Cached Weather

**GET** `/api/v1/weather/latest`

Retrieve the most recent weather data from local storage.

**Query Parameters:**
- `city` (string, required): City name

**Example:**
```bash
curl "http://localhost:8080/api/v1/weather/latest?city=Lisbon"
```

---

### Get Weather History

**GET** `/api/v1/weather/history`

Retrieve historical weather data for a city.

**Query Parameters:**
- `city` (string, required): City name
- `limit` (integer, optional): Maximum number of records (default: 10, max: 100)

**Example:**
```bash
curl "http://localhost:8080/api/v1/weather/history?city=Lisbon&limit=20"
```

**Response:**
```json
[
  {
    "id": 5,
    "city": "Lisbon",
    "temperature": 19.2,
    "fetched_at": "2026-01-29T12:00:00Z",
    ...
  },
  {
    "id": 4,
    "city": "Lisbon",
    "temperature": 18.5,
    "fetched_at": "2026-01-29T11:30:00Z",
    ...
  }
]
```

---

## Error Responses

All errors follow a consistent format:

```json
{
  "error": "Bad Request",
  "message": "city parameter is required"
}
```

**HTTP Status Codes:**
- `400 Bad Request`: Invalid request parameters
- `404 Not Found`: Weather data not found in storage
- `502 Bad Gateway`: External API error
- `503 Service Unavailable`: Storage unavailable
- `500 Internal Server Error`: Unexpected server error

## Project Structure

```
Weather Fetcher/
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration loading and validation
│   ├── domain/
│   │   ├── weather.go           # Domain models
│   │   └── errors.go            # Domain errors
│   ├── client/
│   │   └── weather_client.go    # OpenWeatherMap API client
│   ├── storage/
│   │   └── sqlite_storage.go    # SQLite persistence layer
│   ├── service/
│   │   └── weather_service.go   # Business logic
│   └── handler/
│       ├── weather_handler.go   # HTTP handlers for weather endpoints
│       └── health_handler.go    # Health check handler
├── data/                        # SQLite database (created at runtime)
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## Architecture

The application follows clean architecture principles:

1. **Domain Layer** (`internal/domain`): Core business entities and errors
2. **Client Layer** (`internal/client`): External API integration
3. **Storage Layer** (`internal/storage`): Data persistence
4. **Service Layer** (`internal/service`): Business logic orchestration
5. **Handler Layer** (`internal/handler`): HTTP request handling
6. **Configuration** (`internal/config`): Application configuration
7. **Main** (`cmd/app`): Application bootstrapping

## Key Design Decisions

- **No Hardcoded Values**: All configuration via environment variables
- **Context Propagation**: `context.Context` used throughout for cancellation and timeouts
- **Structured Logging**: Using Go's `slog` package for JSON-structured logs
- **Error Wrapping**: Proper error context with `fmt.Errorf` and `%w`
- **Graceful Shutdown**: Clean shutdown on SIGINT/SIGTERM with configurable timeout
- **Retry Logic**: Automatic retries for transient API failures
- **SQLite Persistence**: Real database storage (not in-memory)
- **Interface-Based Design**: Clear contracts between layers where valuable

## Development

### Running Tests

```bash
go test ./...
```

### Running with Race Detector

```bash
go run -race cmd/app/main.go
```

### Building for Production

```bash
go build -ldflags="-s -w" -o weather-fetcher cmd/app/main.go
```

## Graceful Shutdown

The application handles `SIGINT` (Ctrl+C) and `SIGTERM` signals gracefully:

1. Stops accepting new requests
2. Waits for in-flight requests to complete (up to `SERVER_SHUTDOWN_TIMEOUT`)
3. Closes database connections
4. Exits cleanly

## License

This project is a demonstration of production-grade Go service architecture.

## Getting Your API Key

1. Visit https://openweathermap.org/api
2. Sign up for a free account
3. Navigate to API Keys section
4. Copy your API key
5. Add it to your `.env` file

**Note**: Free tier includes:
- 60 calls/minute
- 1,000,000 calls/month
- Current weather data access

This is sufficient for development and moderate production use.
