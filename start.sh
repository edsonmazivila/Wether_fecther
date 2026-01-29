#!/bin/bash

# Quick start script for Weather Fetcher
# This script checks for required configuration and starts the service

set -e

echo "==================================="
echo "  Weather Fetcher Quick Start"
echo "==================================="
echo ""

# Check if .env file exists
if [ ! -f .env ]; then
    echo "⚠️  No .env file found!"
    echo "Creating .env from .env.example..."
    cp .env.example .env
    echo ""
    echo "✏️  Please edit .env and add your OpenWeatherMap API key:"
    echo "   WEATHER_API_KEY=your_api_key_here"
    echo ""
    echo "Get your free API key at: https://openweathermap.org/api"
    exit 1
fi

# Check if API key is set
source .env
if [ -z "$WEATHER_API_KEY" ] || [ "$WEATHER_API_KEY" = "your_api_key_here" ]; then
    echo "⚠️  WEATHER_API_KEY not configured!"
    echo ""
    echo "Please edit .env and add your OpenWeatherMap API key:"
    echo "   WEATHER_API_KEY=your_actual_api_key"
    echo ""
    echo "Get your free API key at: https://openweathermap.org/api"
    exit 1
fi

echo "✅ Configuration found"
echo ""

# Build the application
echo "🔨 Building application..."
go build -o weather-fetcher cmd/app/main.go
echo "✅ Build successful"
echo ""

# Run the application
echo "🚀 Starting Weather Fetcher service..."
echo "   Server will be available at: http://localhost:${SERVER_PORT:-8080}"
echo "   Press Ctrl+C to stop"
echo ""
echo "-----------------------------------"
echo ""

export $(cat .env | grep -v '^#' | xargs)
./weather-fetcher
