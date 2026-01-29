# Weather Fetcher - Usage Examples

This document provides practical examples for using the Weather Fetcher API.

## Prerequisites

Ensure the service is running:
```bash
./start.sh
# Or manually:
export WEATHER_API_KEY=your_key_here
go run cmd/app/main.go
```

## Basic Examples

### 1. Health Check

Verify the service is running:

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "ok",
  "service": "weather-fetcher"
}
```

---

### 2. Get Weather by City Name

Fetch current weather for a specific city:

```bash
curl "http://localhost:8080/api/v1/weather?city=Lisbon"
```

Other city examples:
```bash
# Single word cities
curl "http://localhost:8080/api/v1/weather?city=London"
curl "http://localhost:8080/api/v1/weather?city=Tokyo"

# Multi-word cities (URL encoded)
curl "http://localhost:8080/api/v1/weather?city=New%20York"
curl "http://localhost:8080/api/v1/weather?city=Los%20Angeles"

# Cities with country code for precision
curl "http://localhost:8080/api/v1/weather?city=Paris,FR"
curl "http://localhost:8080/api/v1/weather?city=Portland,US"
```

---

### 3. Get Weather by Coordinates

Fetch weather using latitude and longitude:

```bash
# Lisbon, Portugal
curl "http://localhost:8080/api/v1/weather?lat=38.7223&lon=-9.1393"

# New York, USA
curl "http://localhost:8080/api/v1/weather?lat=40.7128&lon=-74.0060"

# Tokyo, Japan
curl "http://localhost:8080/api/v1/weather?lat=35.6762&lon=139.6503"
```

---

### 4. Get Latest Cached Weather

Retrieve the most recently fetched weather data from local storage:

```bash
curl "http://localhost:8080/api/v1/weather/latest?city=Lisbon"
```

This is useful for:
- Reducing API calls to OpenWeatherMap
- Checking what's in your local database
- Faster response times (no external API call)

---

### 5. Get Weather History

Retrieve historical weather data for a city:

```bash
# Get last 10 records (default)
curl "http://localhost:8080/api/v1/weather/history?city=Lisbon"

# Get last 20 records
curl "http://localhost:8080/api/v1/weather/history?city=Lisbon&limit=20"

# Get last 50 records
curl "http://localhost:8080/api/v1/weather/history?city=Lisbon&limit=50"

# Maximum allowed is 100
curl "http://localhost:8080/api/v1/weather/history?city=Lisbon&limit=100"
```

---

## Advanced Examples

### Pretty Print JSON Responses

Use `jq` to format JSON output:

```bash
curl -s "http://localhost:8080/api/v1/weather?city=Lisbon" | jq '.'
```

### Extract Specific Fields

Get only temperature:
```bash
curl -s "http://localhost:8080/api/v1/weather?city=Lisbon" | jq '.temperature'
```

Get city and temperature:
```bash
curl -s "http://localhost:8080/api/v1/weather?city=Lisbon" | jq '{city: .city, temperature: .temperature}'
```

### Save Response to File

```bash
curl -s "http://localhost:8080/api/v1/weather?city=Lisbon" > weather_lisbon.json
```

### Batch Requests

Fetch weather for multiple cities:

```bash
#!/bin/bash
cities=("Lisbon" "London" "Paris" "Berlin" "Madrid")

for city in "${cities[@]}"; do
    echo "Fetching weather for $city..."
    curl -s "http://localhost:8080/api/v1/weather?city=$city" | jq '{city: .city, temperature: .temperature, description: .description}'
    echo ""
done
```

---

## Error Handling Examples

### Invalid Request - Missing Parameters

```bash
curl "http://localhost:8080/api/v1/weather"
```

Response (400 Bad Request):
```json
{
  "error": "Bad Request",
  "message": "invalid request: city or coordinates required"
}
```

### Invalid Request - Bad Coordinates

```bash
curl "http://localhost:8080/api/v1/weather?lat=999&lon=999"
```

Response (400 Bad Request):
```json
{
  "error": "Bad Request",
  "message": "invalid latitude: must be between -90 and 90"
}
```

### Resource Not Found

```bash
curl "http://localhost:8080/api/v1/weather/latest?city=NonExistentCity123"
```

Response (404 Not Found):
```json
{
  "error": "Not Found",
  "message": "weather data not found"
}
```

---

## Testing Different Weather Conditions

Try cities with different climates:

```bash
# Desert climate (Dubai)
curl -s "http://localhost:8080/api/v1/weather?city=Dubai" | jq '{city: .city, temp: .temperature, humidity: .humidity}'

# Arctic climate (Reykjavik)
curl -s "http://localhost:8080/api/v1/weather?city=Reykjavik" | jq '{city: .city, temp: .temperature, wind_speed: .wind_speed}'

# Tropical climate (Singapore)
curl -s "http://localhost:8080/api/v1/weather?city=Singapore" | jq '{city: .city, temp: .temperature, humidity: .humidity}'

# High altitude (La Paz)
curl -s "http://localhost:8080/api/v1/weather?city=La%20Paz,BO" | jq '{city: .city, temp: .temperature, pressure: .pressure}'
```

---

## Using with Programming Languages

### Python Example

```python
import requests
import json

def get_weather(city):
    url = f"http://localhost:8080/api/v1/weather?city={city}"
    response = requests.get(url)
    
    if response.status_code == 200:
        weather = response.json()
        print(f"Weather in {weather['city']}, {weather['country']}:")
        print(f"  Temperature: {weather['temperature']}°C")
        print(f"  Feels like: {weather['feels_like']}°C")
        print(f"  Description: {weather['description']}")
        print(f"  Humidity: {weather['humidity']}%")
    else:
        print(f"Error: {response.status_code}")
        print(response.json())

get_weather("Lisbon")
```

### JavaScript (Node.js) Example

```javascript
const fetch = require('node-fetch');

async function getWeather(city) {
    const url = `http://localhost:8080/api/v1/weather?city=${city}`;
    const response = await fetch(url);
    
    if (response.ok) {
        const weather = await response.json();
        console.log(`Weather in ${weather.city}, ${weather.country}:`);
        console.log(`  Temperature: ${weather.temperature}°C`);
        console.log(`  Feels like: ${weather.feels_like}°C`);
        console.log(`  Description: ${weather.description}`);
        console.log(`  Humidity: ${weather.humidity}%`);
    } else {
        console.error(`Error: ${response.status}`);
        console.error(await response.json());
    }
}

getWeather('Lisbon');
```

---

## Monitoring and Logging

The service outputs structured JSON logs. View them with:

```bash
# Follow logs in real-time
./weather-fetcher 2>&1 | jq '.'

# Filter for specific log levels
./weather-fetcher 2>&1 | jq 'select(.level == "ERROR")'

# Filter for specific operations
./weather-fetcher 2>&1 | jq 'select(.msg == "http request")'
```

---

## Performance Testing

Test API performance with multiple concurrent requests:

```bash
# Install Apache Bench if not available: sudo apt install apache2-utils

# 100 requests, 10 concurrent
ab -n 100 -c 10 "http://localhost:8080/api/v1/weather?city=Lisbon"

# Or use wrk for more advanced testing
wrk -t4 -c100 -d30s "http://localhost:8080/api/v1/weather?city=Lisbon"
```

---

## Database Inspection

The SQLite database is stored at `./data/weather.db` (by default). You can inspect it:

```bash
# Install sqlite3 if needed: sudo apt install sqlite3

# Open database
sqlite3 ./data/weather.db

# View schema
.schema

# Query recent weather data
SELECT city, temperature, fetched_at FROM weather ORDER BY fetched_at DESC LIMIT 10;

# Count records per city
SELECT city, COUNT(*) as count FROM weather GROUP BY city ORDER BY count DESC;

# Exit
.quit
```

---

## Tips and Best Practices

1. **Rate Limiting**: OpenWeatherMap free tier allows 60 calls/minute. Use `/api/v1/weather/latest` for cached data.

2. **City Names**: Use country codes for cities with common names (e.g., `Portland,US` vs `Portland,ME`).

3. **Coordinates**: More precise than city names, especially for small towns.

4. **History**: Build your own dataset by regularly fetching weather data.

5. **Error Handling**: Always check HTTP status codes in your applications.

6. **Caching**: The service automatically caches all fetched data in SQLite.

---

## Troubleshooting

### Service won't start

```bash
# Check if port is already in use
lsof -i :8080

# Try a different port
export SERVER_PORT=8081
./weather-fetcher
```

### API Key Issues

```bash
# Verify API key is set
echo $WEATHER_API_KEY

# Test directly with OpenWeatherMap
curl "https://api.openweathermap.org/data/2.5/weather?q=Lisbon&appid=YOUR_KEY"
```

### Database Errors

```bash
# Ensure data directory exists and is writable
mkdir -p ./data
chmod 755 ./data

# Check disk space
df -h .
```

---

For more information, see the main [README.md](README.md).
