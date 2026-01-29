package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/edson-mazvila/weather-fetcher/internal/domain"
	"github.com/edson-mazvila/weather-fetcher/internal/service"
)

// WeatherHandler handles HTTP requests for weather data.
type WeatherHandler struct {
	service *service.WeatherService
	logger  *slog.Logger
}

// NewWeatherHandler creates a new weather handler.
func NewWeatherHandler(service *service.WeatherService, logger *slog.Logger) *WeatherHandler {
	return &WeatherHandler{
		service: service,
		logger:  logger,
	}
}

// errorResponse represents an API error response.
type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// GetWeather handles GET /api/v1/weather requests.
func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	city := r.URL.Query().Get("city")
	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")

	req := &domain.WeatherRequest{
		City: city,
	}

	if latStr != "" && lonStr != "" {
		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			h.respondError(w, http.StatusBadRequest, "invalid latitude parameter", err)
			return
		}

		lon, err := strconv.ParseFloat(lonStr, 64)
		if err != nil {
			h.respondError(w, http.StatusBadRequest, "invalid longitude parameter", err)
			return
		}

		req.Latitude = lat
		req.Longitude = lon
	}

	weather, err := h.service.GetWeather(ctx, req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, weather)
}

// GetLatest handles GET /api/v1/weather/latest requests.
func (h *WeatherHandler) GetLatest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	city := r.URL.Query().Get("city")
	if city == "" {
		h.respondError(w, http.StatusBadRequest, "city parameter is required", nil)
		return
	}

	weather, err := h.service.GetLatestWeather(ctx, city)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, weather)
}

// GetHistory handles GET /api/v1/weather/history requests.
func (h *WeatherHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	city := r.URL.Query().Get("city")
	if city == "" {
		h.respondError(w, http.StatusBadRequest, "city parameter is required", nil)
		return
	}

	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil {
			h.respondError(w, http.StatusBadRequest, "invalid limit parameter", err)
			return
		}
		limit = parsedLimit
	}

	history, err := h.service.GetWeatherHistory(ctx, city, limit)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, history)
}

// handleServiceError maps service errors to HTTP responses.
func (h *WeatherHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidRequest),
		errors.Is(err, domain.ErrInvalidLatitude),
		errors.Is(err, domain.ErrInvalidLongitude):
		h.respondError(w, http.StatusBadRequest, "invalid request", err)
	case errors.Is(err, domain.ErrWeatherNotFound):
		h.respondError(w, http.StatusNotFound, "weather data not found", err)
	case errors.Is(err, domain.ErrExternalAPI):
		h.respondError(w, http.StatusBadGateway, "external API error", err)
	case errors.Is(err, domain.ErrStorageUnavailable):
		h.respondError(w, http.StatusServiceUnavailable, "storage unavailable", err)
	default:
		h.respondError(w, http.StatusInternalServerError, "internal server error", err)
	}
}

// respondJSON sends a JSON response.
func (h *WeatherHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", slog.String("error", err.Error()))
	}
}

// respondError sends an error response.
func (h *WeatherHandler) respondError(w http.ResponseWriter, status int, message string, err error) {
	response := errorResponse{
		Error:   http.StatusText(status),
		Message: message,
	}

	if err != nil {
		h.logger.Error("request error",
			slog.String("message", message),
			slog.String("error", err.Error()),
			slog.Int("status", status),
		)
	}

	h.respondJSON(w, status, response)
}
