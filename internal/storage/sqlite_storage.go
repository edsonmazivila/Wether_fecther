package storage

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/edson-mazvila/weather-fetcher/internal/config"
	"github.com/edson-mazvila/weather-fetcher/internal/domain"
)

// SQLiteStorage handles weather data persistence using SQLite.
type SQLiteStorage struct {
	db     *sql.DB
	logger *slog.Logger
}

// NewSQLiteStorage creates a new SQLite storage instance.
func NewSQLiteStorage(cfg config.DatabaseConfig, logger *slog.Logger) (*SQLiteStorage, error) {
	if err := ensureDir(cfg.Path); err != nil {
		return nil, fmt.Errorf("failed to ensure database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	storage := &SQLiteStorage{
		db:     db,
		logger: logger,
	}

	if err := storage.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	logger.Info("database initialized successfully", slog.String("path", cfg.Path))

	return storage, nil
}

// migrate creates the necessary database schema.
func (s *SQLiteStorage) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS weather (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		city TEXT NOT NULL,
		country TEXT NOT NULL,
		latitude REAL NOT NULL,
		longitude REAL NOT NULL,
		temperature REAL NOT NULL,
		feels_like REAL NOT NULL,
		temp_min REAL NOT NULL,
		temp_max REAL NOT NULL,
		pressure INTEGER NOT NULL,
		humidity INTEGER NOT NULL,
		description TEXT NOT NULL,
		wind_speed REAL NOT NULL,
		cloudiness INTEGER NOT NULL,
		fetched_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_city ON weather(city);
	CREATE INDEX IF NOT EXISTS idx_fetched_at ON weather(fetched_at);
	`

	_, err := s.db.Exec(query)
	return err
}

// Save persists weather data to the database.
func (s *SQLiteStorage) Save(ctx context.Context, weather *domain.Weather) error {
	query := `
	INSERT INTO weather (
		city, country, latitude, longitude, temperature, feels_like,
		temp_min, temp_max, pressure, humidity, description,
		wind_speed, cloudiness, fetched_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.ExecContext(ctx, query,
		weather.City,
		weather.Country,
		weather.Latitude,
		weather.Longitude,
		weather.Temperature,
		weather.FeelsLike,
		weather.TempMin,
		weather.TempMax,
		weather.Pressure,
		weather.Humidity,
		weather.Description,
		weather.WindSpeed,
		weather.Cloudiness,
		weather.FetchedAt,
	)
	if err != nil {
		return fmt.Errorf("%w: failed to save weather data: %v", domain.ErrStorageUnavailable, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}

	weather.ID = id
	s.logger.InfoContext(ctx, "weather data saved",
		slog.Int64("id", id),
		slog.String("city", weather.City),
	)

	return nil
}

// GetLatest retrieves the most recent weather data for a city.
func (s *SQLiteStorage) GetLatest(ctx context.Context, city string) (*domain.Weather, error) {
	query := `
	SELECT id, city, country, latitude, longitude, temperature, feels_like,
		   temp_min, temp_max, pressure, humidity, description,
		   wind_speed, cloudiness, fetched_at
	FROM weather
	WHERE city = ?
	ORDER BY fetched_at DESC
	LIMIT 1
	`

	var weather domain.Weather
	var fetchedAt string

	err := s.db.QueryRowContext(ctx, query, city).Scan(
		&weather.ID,
		&weather.City,
		&weather.Country,
		&weather.Latitude,
		&weather.Longitude,
		&weather.Temperature,
		&weather.FeelsLike,
		&weather.TempMin,
		&weather.TempMax,
		&weather.Pressure,
		&weather.Humidity,
		&weather.Description,
		&weather.WindSpeed,
		&weather.Cloudiness,
		&fetchedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrWeatherNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query weather data: %v", domain.ErrStorageUnavailable, err)
	}

	weather.FetchedAt, err = time.Parse("2006-01-02 15:04:05", fetchedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse fetched_at timestamp: %w", err)
	}

	return &weather, nil
}

// GetHistory retrieves historical weather data for a city.
func (s *SQLiteStorage) GetHistory(ctx context.Context, city string, limit int) ([]*domain.Weather, error) {
	query := `
	SELECT id, city, country, latitude, longitude, temperature, feels_like,
		   temp_min, temp_max, pressure, humidity, description,
		   wind_speed, cloudiness, fetched_at
	FROM weather
	WHERE city = ?
	ORDER BY fetched_at DESC
	LIMIT ?
	`

	rows, err := s.db.QueryContext(ctx, query, city, limit)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query weather history: %v", domain.ErrStorageUnavailable, err)
	}
	defer rows.Close()

	var results []*domain.Weather
	for rows.Next() {
		var weather domain.Weather
		var fetchedAt string

		err := rows.Scan(
			&weather.ID,
			&weather.City,
			&weather.Country,
			&weather.Latitude,
			&weather.Longitude,
			&weather.Temperature,
			&weather.FeelsLike,
			&weather.TempMin,
			&weather.TempMax,
			&weather.Pressure,
			&weather.Humidity,
			&weather.Description,
			&weather.WindSpeed,
			&weather.Cloudiness,
			&fetchedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan weather row: %w", err)
		}

		weather.FetchedAt, err = time.Parse("2006-01-02 15:04:05", fetchedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to parse fetched_at timestamp: %w", err)
		}

		results = append(results, &weather)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating weather rows: %w", err)
	}

	return results, nil
}

// Close closes the database connection.
func (s *SQLiteStorage) Close() error {
	s.logger.Info("closing database connection")
	return s.db.Close()
}

// ensureDir ensures the directory for the database file exists.
func ensureDir(dbPath string) error {
	dir := filepath.Dir(dbPath)
	if dir == "." || dir == "/" {
		return nil
	}

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}
