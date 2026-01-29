package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/edson-mazvila/weather-fetcher/internal/config"
	"github.com/edson-mazvila/weather-fetcher/internal/domain"
)

// WeatherClient handles communication with the OpenWeatherMap API.
type WeatherClient struct {
	httpClient *http.Client
	config     config.WeatherConfig
	logger     *slog.Logger
}

// NewWeatherClient creates a new weather API client.
func NewWeatherClient(cfg config.WeatherConfig, logger *slog.Logger) *WeatherClient {
	return &WeatherClient{
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		config: cfg,
		logger: logger,
	}
}

// openWeatherResponse represents the API response from OpenWeatherMap.
type openWeatherResponse struct {
	Coord struct {
		Lon float64 `json:"lon"`
		Lat float64 `json:"lat"`
	} `json:"coord"`
	Weather []struct {
		Description string `json:"description"`
		Main        string `json:"main"`
	} `json:"weather"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Clouds struct {
		All int `json:"all"`
	} `json:"clouds"`
	Sys struct {
		Country string `json:"country"`
	} `json:"sys"`
	Name string `json:"name"`
}

// FetchWeatherByCity retrieves weather data for a given city.
func (c *WeatherClient) FetchWeatherByCity(ctx context.Context, city string) (*domain.Weather, error) {
	apiURL := fmt.Sprintf("%s/weather", c.config.BaseURL)
	params := url.Values{}
	params.Add("q", city)
	params.Add("appid", c.config.APIKey)
	params.Add("units", "metric")

	return c.fetchWeather(ctx, apiURL, params)
}

// FetchWeatherByCoordinates retrieves weather data for given coordinates.
func (c *WeatherClient) FetchWeatherByCoordinates(ctx context.Context, lat, lon float64) (*domain.Weather, error) {
	apiURL := fmt.Sprintf("%s/weather", c.config.BaseURL)
	params := url.Values{}
	params.Add("lat", fmt.Sprintf("%f", lat))
	params.Add("lon", fmt.Sprintf("%f", lon))
	params.Add("appid", c.config.APIKey)
	params.Add("units", "metric")

	return c.fetchWeather(ctx, apiURL, params)
}

// fetchWeather performs the actual HTTP request with retry logic.
func (c *WeatherClient) fetchWeather(ctx context.Context, apiURL string, params url.Values) (*domain.Weather, error) {
	fullURL := fmt.Sprintf("%s?%s", apiURL, params.Encode())

	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			c.logger.InfoContext(ctx, "retrying weather API call",
				slog.Int("attempt", attempt),
				slog.Int("max_retries", c.config.MaxRetries),
			)
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("context cancelled during retry: %w", ctx.Err())
			case <-time.After(c.config.RetryDelay):
			}
		}

		weather, err := c.doRequest(ctx, fullURL)
		if err == nil {
			return weather, nil
		}

		lastErr = err
		c.logger.WarnContext(ctx, "weather API call failed",
			slog.String("error", err.Error()),
			slog.Int("attempt", attempt+1),
		)

		if !c.isRetryable(err) {
			break
		}
	}

	return nil, fmt.Errorf("%w: %v", domain.ErrExternalAPI, lastErr)
}

// doRequest performs a single HTTP request.
func (c *WeatherClient) doRequest(ctx context.Context, fullURL string) (*domain.Weather, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp openWeatherResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return c.mapToWeather(&apiResp), nil
}

// mapToWeather converts API response to domain model.
func (c *WeatherClient) mapToWeather(resp *openWeatherResponse) *domain.Weather {
	description := ""
	if len(resp.Weather) > 0 {
		description = resp.Weather[0].Description
	}

	return &domain.Weather{
		City:        resp.Name,
		Country:     resp.Sys.Country,
		Latitude:    resp.Coord.Lat,
		Longitude:   resp.Coord.Lon,
		Temperature: resp.Main.Temp,
		FeelsLike:   resp.Main.FeelsLike,
		TempMin:     resp.Main.TempMin,
		TempMax:     resp.Main.TempMax,
		Pressure:    resp.Main.Pressure,
		Humidity:    resp.Main.Humidity,
		Description: description,
		WindSpeed:   resp.Wind.Speed,
		Cloudiness:  resp.Clouds.All,
		FetchedAt:   time.Now().UTC(),
	}
}

// isRetryable determines if an error is retryable.
func (c *WeatherClient) isRetryable(err error) bool {
	return true
}
