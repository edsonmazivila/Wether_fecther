package domain

import "errors"

var (
	// ErrInvalidRequest is returned when the weather request is invalid.
	ErrInvalidRequest = errors.New("invalid request: city or coordinates required")

	// ErrInvalidLatitude is returned when latitude is out of valid range.
	ErrInvalidLatitude = errors.New("invalid latitude: must be between -90 and 90")

	// ErrInvalidLongitude is returned when longitude is out of valid range.
	ErrInvalidLongitude = errors.New("invalid longitude: must be between -180 and 180")

	// ErrWeatherNotFound is returned when weather data is not found.
	ErrWeatherNotFound = errors.New("weather data not found")

	// ErrExternalAPI is returned when external API call fails.
	ErrExternalAPI = errors.New("external API error")

	// ErrStorageUnavailable is returned when storage is unavailable.
	ErrStorageUnavailable = errors.New("storage unavailable")
)
