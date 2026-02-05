# cURL Examples for Flight Search API

## Prerequisites

Make sure the server is running:
```bash
go run main.go
# or
make run
```

Server will be available at: `http://localhost:8080`

---

## 1. Basic Flight Search

**Simple search with required parameters:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1"
```

**With pretty JSON output:**

```bash
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1" | jq .
```

---

## 2. Flight Search with Pagination

**First page (default):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=2&page=1&page_size=10"
```

**Second page:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=2&page=2&page_size=10"
```

**Large page size:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&page=1&page_size=50"
```

---

## 3. Flight Search with Return Date

**Round trip:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&return_date=2026-03-20&passengers=2"
```

---

## 4. Flight Search with Cabin Class

**Economy class:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&class=economy"
```

**Business class:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&class=business"
```

**First class:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&class=first"
```

---

## 5. Multiple Passengers

**2 passengers:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=2"
```

**4 passengers:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=4"
```

---

## 6. Different Routes

**Delhi to Mumbai:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1"
```

**Mumbai to Bangalore:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=BOM&destination=BLR&depart_date=2026-03-15&passengers=1"
```

**Delhi to Bangalore:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BLR&depart_date=2026-03-15&passengers=1"
```

**Delhi to Chennai:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=MAA&depart_date=2026-03-15&passengers=1"
```

---

## 7. Health Check

**Check if API is running:**

```bash
curl http://localhost:8080/api/v1/health
```

**With pretty output:**

```bash
curl -s http://localhost:8080/api/v1/health | jq .
```

---

## 8. API Information

**Get API endpoints:**

```bash
curl http://localhost:8080/
```

**With pretty output:**

```bash
curl -s http://localhost:8080/ | jq .
```

---

## 9. View Response Headers

**See provider metadata in headers:**

```bash
curl -i "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1"
```

**Headers to look for:**
- `X-Total-Providers`: Total number of providers queried
- `X-Success-Providers`: Number of successful providers
- `X-Failed-Providers`: Number of failed providers
- `X-Search-Duration`: Total search duration

---

## 10. Error Cases

**Missing required parameter (origin):**

```bash
curl "http://localhost:8080/api/v1/flights/search?destination=BOM&depart_date=2026-03-15&passengers=1"
```

**Invalid date format:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026/03/15&passengers=1"
```

**Invalid passengers (negative):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=-1"
```

---

## 11. Flight Search with Sorting

**Sort by price (lowest first - default):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=asc"
```

**Sort by price (highest first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=desc"
```

**Sort by duration (shortest flights first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=duration&sort_order=asc"
```

**Sort by duration (longest flights first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=duration&sort_order=desc"
```

**Sort by departure time (earliest first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=departure_time&sort_order=asc"
```

**Sort by arrival time (earliest first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=arrival_time&sort_order=asc"
```

**Sort by stops (non-stop flights first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=stops&sort_order=asc"
```

**Sort by stops (most stops first):**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=stops&sort_order=desc"
```

---

## 12. Combined: Sorting + Pagination

**Sort by price and paginate:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=asc&page=1&page_size=10"
```

**Sort by duration, get second page:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=duration&sort_order=asc&page=2&page_size=5"
```

**Sort by price (descending) with large page size:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=desc&page=1&page_size=20"
```

---

## 13. Complete Example with All Parameters

**Full featured request with all options:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&return_date=2026-03-20&passengers=2&class=economy&page=1&page_size=20&sort_by=price&sort_order=asc"
```

---

## 14. Using jq for Better Output

**Install jq (if not installed):**
```bash
# macOS
brew install jq

# Linux
sudo apt-get install jq
```

**Pretty print JSON:**

```bash
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1" | jq .
```

**Extract specific fields:**

```bash
# Get only flight IDs and prices (sorted by price)
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=asc" | jq '.flights[] | {id, price, provider, airline}'

# Get cheapest 5 flights
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=price&sort_order=asc&page_size=5" | jq '.flights[] | {price, airline, duration_minutes}'

# Get total count
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1" | jq '.total_count'

# Get pagination info
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1" | jq '{page, page_size, total_pages, total_count}'

# Get flights sorted by duration (shortest first)
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1&sort_by=duration&sort_order=asc" | jq '.flights[] | {airline, duration_minutes, price, stops}'
```

---

## 15. Testing Different Dates

**Today's date:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=$(date +%Y-%m-%d)&passengers=1"
```

**Next week:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=$(date -v+7d +%Y-%m-%d)&passengers=1"
```

**Specific future date:**

```bash
curl "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-06-15&passengers=1"
```

---

## 16. Save Response to File

**Save JSON response:**

```bash
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1" > response.json
```

**Pretty save:**

```bash
curl -s "http://localhost:8080/api/v1/flights/search?origin=DEL&destination=BOM&depart_date=2026-03-15&passengers=1" | jq . > response.json
```

---

## Quick Reference

### Required Parameters:
- `origin` - Origin airport code (e.g., DEL, BOM, BLR)
- `destination` - Destination airport code
- `depart_date` - Departure date (YYYY-MM-DD format)
- `passengers` - Number of passengers (integer, min: 1)

### Optional Parameters:
- `return_date` - Return date (YYYY-MM-DD format)
- `class` - Cabin class (economy, business, first)
- `page` - Page number (default: 1)
- `page_size` - Results per page (default: 10, max: 100)
- `sort_by` - Sort field: `price`, `duration`, `departure_time`, `arrival_time`, `stops` (default: `price`)
- `sort_order` - Sort order: `asc` or `desc` (default: `asc`)

### Sorting Options:
- **sort_by values:**
  - `price` - Sort by flight price (default)
  - `duration` - Sort by flight duration in minutes
  - `departure_time` - Sort by departure time
  - `arrival_time` - Sort by arrival time
  - `stops` - Sort by number of stops

- **sort_order values:**
  - `asc` - Ascending order (default)
  - `desc` - Descending order

### Example Response:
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
