package domain

import "time"

// Weather represents the normalized weather data in our domain model.
type Weather struct {
	ID          int64     `json:"id"`
	City        string    `json:"city"`
	Country     string    `json:"country"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	Temperature float64   `json:"temperature"`
	FeelsLike   float64   `json:"feels_like"`
	TempMin     float64   `json:"temp_min"`
	TempMax     float64   `json:"temp_max"`
	Pressure    int       `json:"pressure"`
	Humidity    int       `json:"humidity"`
	Description string    `json:"description"`
	WindSpeed   float64   `json:"wind_speed"`
	Cloudiness  int       `json:"cloudiness"`
	FetchedAt   time.Time `json:"fetched_at"`
}

// WeatherRequest represents a request to fetch weather data.
type WeatherRequest struct {
	City      string
	Latitude  float64
	Longitude float64
}

// Validate checks if the weather request contains valid data.
func (r *WeatherRequest) Validate() error {
	if r.City == "" && (r.Latitude == 0 && r.Longitude == 0) {
		return ErrInvalidRequest
	}
	if r.Latitude != 0 || r.Longitude != 0 {
		if r.Latitude < -90 || r.Latitude > 90 {
			return ErrInvalidLatitude
		}
		if r.Longitude < -180 || r.Longitude > 180 {
			return ErrInvalidLongitude
		}
	}
	return nil
}
