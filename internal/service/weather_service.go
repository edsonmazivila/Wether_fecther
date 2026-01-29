package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/edson-mazvila/weather-fetcher/internal/domain"
)

// WeatherClient defines the interface for fetching weather data from external API.
type WeatherClient interface {
	FetchWeatherByCity(ctx context.Context, city string) (*domain.Weather, error)
	FetchWeatherByCoordinates(ctx context.Context, lat, lon float64) (*domain.Weather, error)
}

// WeatherStorage defines the interface for persisting weather data.
type WeatherStorage interface {
	Save(ctx context.Context, weather *domain.Weather) error
	GetLatest(ctx context.Context, city string) (*domain.Weather, error)
	GetHistory(ctx context.Context, city string, limit int) ([]*domain.Weather, error)
}

// WeatherService orchestrates weather data operations.
type WeatherService struct {
	client  WeatherClient
	storage WeatherStorage
	logger  *slog.Logger
}

// NewWeatherService creates a new weather service.
func NewWeatherService(client WeatherClient, storage WeatherStorage, logger *slog.Logger) *WeatherService {
	return &WeatherService{
		client:  client,
		storage: storage,
		logger:  logger,
	}
}

// GetWeather retrieves weather data based on the request.
// It fetches from the external API and persists the result.
func (s *WeatherService) GetWeather(ctx context.Context, req *domain.WeatherRequest) (*domain.Weather, error) {
	if err := req.Validate(); err != nil {
		s.logger.WarnContext(ctx, "invalid weather request", slog.String("error", err.Error()))
		return nil, err
	}

	var weather *domain.Weather
	var err error

	if req.City != "" {
		s.logger.InfoContext(ctx, "fetching weather by city", slog.String("city", req.City))
		weather, err = s.client.FetchWeatherByCity(ctx, req.City)
	} else {
		s.logger.InfoContext(ctx, "fetching weather by coordinates",
			slog.Float64("latitude", req.Latitude),
			slog.Float64("longitude", req.Longitude),
		)
		weather, err = s.client.FetchWeatherByCoordinates(ctx, req.Latitude, req.Longitude)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather data: %w", err)
	}

	if err := s.storage.Save(ctx, weather); err != nil {
		s.logger.ErrorContext(ctx, "failed to save weather data",
			slog.String("error", err.Error()),
			slog.String("city", weather.City),
		)
	}

	s.logger.InfoContext(ctx, "weather data retrieved successfully",
		slog.String("city", weather.City),
		slog.Float64("temperature", weather.Temperature),
	)

	return weather, nil
}

// GetLatestWeather retrieves the most recent cached weather data for a city.
func (s *WeatherService) GetLatestWeather(ctx context.Context, city string) (*domain.Weather, error) {
	s.logger.InfoContext(ctx, "retrieving latest weather from storage", slog.String("city", city))

	weather, err := s.storage.GetLatest(ctx, city)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest weather: %w", err)
	}

	return weather, nil
}

// GetWeatherHistory retrieves historical weather data for a city.
func (s *WeatherService) GetWeatherHistory(ctx context.Context, city string, limit int) ([]*domain.Weather, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	s.logger.InfoContext(ctx, "retrieving weather history",
		slog.String("city", city),
		slog.Int("limit", limit),
	)

	history, err := s.storage.GetHistory(ctx, city, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get weather history: %w", err)
	}

	return history, nil
}
