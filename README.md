# Flight Search API

A high-performance flight search aggregator that queries multiple providers concurrently and returns aggregated results with pagination support.

## Features

- **Multi-Provider Support**: Aggregates flight data from 5 providers (3 JSON-based, 2 XML-based)
- **Concurrent Searches**: All providers are queried simultaneously for optimal performance
- **Retry Mechanism**: Automatic retry with exponential backoff for failed requests
- **Pagination**: Built-in pagination support for large result sets
- **Low Latency**: Optimized for minimal response time
- **Graceful Shutdown**: Handles server shutdown gracefully

## Project Structure

```
flights/
├── main.go                          # Application entry point
├── config/
│   └── config.go                    # Configuration management
├── internal/
│   ├── domain/
│   │   └── models.go                # Domain models (Flight, SearchRequest, SearchResponse)
│   ├── providers/
│   │   ├── provider.go              # Provider interface
│   │   ├── retry.go                 # Retry mechanism
│   │   ├── skyway_json.go           # JSON provider 1
│   │   ├── jetstream_json.go        # JSON provider 2
│   │   ├── airglide_json.go         # JSON provider 3
│   │   ├── cloudwings_xml.go        # XML provider 1
│   │   └── skyroute_xml.go          # XML provider 2
│   ├── aggregator/
│   │   └── aggregator.go            # Concurrent aggregation logic
│   └── api/
│       ├── handler.go               # HTTP handlers
│       └── router.go                # Gin router setup
└── go.mod
```

## Getting Started

### Prerequisites

- Go 1.23 or higher
- No external dependencies needed (uses mock providers)

### Installation

```bash
# Clone or navigate to the project
cd flights

# Download dependencies
go mod download

# Build the application
go build -o flights-api
```

### Running the Server

**Option 1: Run directly**
```bash
# Run directly
go run main.go

# Or run the built binary
./flights-api
```

**Option 2: Using Docker**
```bash
# Build and run with Docker
docker build -t flights-api .
docker run -p 8080:8080 flights-api
```

**Option 3: Using Docker Compose**
```bash
# Build and run with docker-compose
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the service
docker-compose down
```

The server will start on `http://localhost:8080`

## API Documentation

### Search Flights

Search for flights across all providers with pagination and sorting support.

**Endpoint:** `GET /api/v1/flights/search`

**Query Parameters:**

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `origin` | string | Yes | Origin airport code | DEL |
| `destination` | string | Yes | Destination airport code | BOM |
| `depart_date` | string | Yes | Departure date (YYYY-MM-DD) | 2026-03-15 |
| `return_date` | string | No | Return date (YYYY-MM-DD) | 2026-03-20 |
| `passengers` | integer | Yes | Number of passengers | 2 |
| `class` | string | No | Cabin class (economy/business/first) | economy |
| `page` | integer | No | Page number (default: 1) | 1 |
| `page_size` | integer | No | Results per page (default: 10, max: 100) | 20 |
| `sort_by` | string | No | Sort field: `price`, `duration`, `departure_time`, `arrival_time`, `stops` (default: `price`) | price |
| `sort_order` | string | No | Sort order: `asc` or `desc` (default: `asc`) | asc |

**Sorting Options:**

- **`sort_by`**: Field to sort by
  - `price` - Sort by flight price (default)
  - `duration` - Sort by flight duration in minutes
  - `departure_time` - Sort by departure time
  - `arrival_time` - Sort by arrival time
  - `stops` - Sort by number of stops

- **`sort_order`**: Sort direction
  - `asc` - Ascending order (default)
  - `desc` - Descending order

**Example Request:**

```bash
# Basic search with default sorting (price ascending)
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=2&class=economy&page=1&page_size=10"

# Search with sorting by price (lowest first)
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=2&sort_by=price&sort_order=asc"

# Search with sorting by duration (shortest first)
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=2&sort_by=duration&sort_order=asc"
```

**Example Response:**

```json
{
  "flights": [
    {
      "id": "SW-1709856789-1",
      "provider": "Skyway",
      "origin": "DEL",
      "destination": "BOM",
      "depart_time": "2026-03-15T02:00:00+05:30",
      "arrival_time": "2026-03-15T05:00:00+05:30",
      "duration_minutes": 180,
      "price": 5499.00,
      "currency": "INR",
      "airline": "Skyway Airlines",
      "flight_number": "SW101",
      "class": "economy",
      "available_seats": 45,
      "stops": 0
    }
  ],
  "total_count": 22,
  "page": 1,
  "page_size": 10,
  "total_pages": 3
}
```

**Response Headers:**

- `X-Total-Providers`: Total number of providers queried
- `X-Success-Providers`: Number of providers that succeeded
- `X-Failed-Providers`: Number of providers that failed
- `X-Search-Duration`: Total search duration

### Health Check

Check if the API is running.

**Endpoint:** `GET /api/v1/health`

**Example Request:**

```bash
curl http://localhost:8080/api/v1/health
```

**Example Response:**

```json
{
  "status": "healthy",
  "time": "2026-02-04T10:30:00Z"
}
```

### Root Endpoint

Get API information.

**Endpoint:** `GET /`

**Example Response:**

```json
{
  "service": "Flight Search API",
  "version": "1.0.0",
  "endpoints": {
    "search": "/api/v1/flights/search",
    "health": "/api/v1/health"
  }
}
```

## Architecture

### Providers

The system includes 5 mock flight providers:

**JSON-based Providers:**
1. **Skyway** - Returns 4 flights
2. **Jetstream** - Returns 5 flights
3. **Airglide** - Returns 4 flights

**XML-based Providers:**
4. **Cloudwings** - Returns 4 flights (XML format)
5. **Skyroute** - Returns 5 flights (XML format)

Each provider:
- Simulates network latency (40-150ms)
- Has a 10% chance of failure for testing retry mechanism
- Includes retry logic with exponential backoff
- Returns unique flight data

### Aggregation

The aggregator:
- Calls all providers concurrently using goroutines
- Waits for all providers to complete or timeout
- Aggregates successful results
- Logs provider failures
- Returns combined results with metadata

### Performance

- **Concurrent Execution**: All providers called simultaneously
- **Timeouts**: 5-second timeout per provider search
- **Retry Logic**: Up to 3 attempts with exponential backoff
- **Low Latency**: Typical response time < 500ms

## Configuration

Configuration is managed in `config/config.go`:

```go
Server:
  Port: 8080
  ReadTimeout: 10s
  WriteTimeout: 10s
  ShutdownTimeout: 5s

Providers:
  SearchTimeout: 5s
  RetryAttempts: 3
```

## Development

### Adding a New Provider

1. Create a new file in `internal/providers/`
2. Implement the `Provider` interface:
   ```go
   type Provider interface {
       Name() string
       Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error)
       HealthCheck(ctx context.Context) error
   }
   ```
3. Add the provider to `initializeProviders()` in `main.go`

### Testing

```bash
# Run a quick test search
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1"

# Test pagination
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&page=2&page_size=5"

# Test sorting by price (lowest first)
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=asc"

# Test sorting by duration
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=duration&sort_order=asc"

# Test combined sorting and pagination
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=asc&page=1&page_size=10"

# Test health check
curl http://localhost:8080/api/v1/health
```

## Logs

The application provides detailed logging:

```
2026/02/04 10:30:00 Starting Flight Search API...
2026/02/04 10:30:00 Configuration loaded: Port=8080, Timeout=5s
2026/02/04 10:30:00 Initialized 5 providers
2026/02/04 10:30:00 Flight aggregator created
2026/02/04 10:30:00 Router configured
2026/02/04 10:30:00 Server starting on port 8080
2026/02/04 10:30:00 API endpoint: http://localhost:8080/api/v1/flights/search
```

## Docker Deployment

### Using Dockerfile

**Build the image:**
```bash
docker build -t flights-api .
```

**Run the container:**
```bash
docker run -p 8080:8080 flights-api
```

**Or use Makefile:**
```bash
make docker-build
make docker-run
```

### Using Docker Compose

**Start the service:**
```bash
docker-compose up -d
```

**View logs:**
```bash
docker-compose logs -f
```

**Stop the service:**
```bash
docker-compose down
```

**Or use Makefile:**
```bash
make docker-up      # Start services
make docker-logs    # View logs
make docker-down    # Stop services
make docker-clean   # Clean up resources
```

The API will be available at `http://localhost:8080`

### Docker Features

- **Multi-stage build**: Optimized image size (~15MB)
- **Health checks**: Automatic health monitoring
- **Timezone**: Set to IST (Asia/Kolkata)
- **Port**: Exposes port 8080
- **Restart policy**: Automatically restarts on failure

## Future Enhancements

- Implement caching for repeated searches
- Add authentication and rate limiting
- Support for multi-city and complex itineraries
- Real-time price updates
- Filter by airline, stops, time of day
- Integration with real provider APIs
- Multi-field sorting (e.g., price then duration)

## License

MIT
