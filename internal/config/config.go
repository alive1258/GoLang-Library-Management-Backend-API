package config

import (
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	AppPort string
	LogLevel string

	DatabaseURL string

	JWTSecret        string
	JWTAccessExpiry  time.Duration
	JWTRefreshExpiry time.Duration

	BcryptCost int

	// Library policy
	MaxBorrowLimit        int
	LoanPeriodDays        int
	RenewalLimit          int
	DailyFineRate         float64
	MaxReservations       int
	ReservationExpiryDays int
}

func Load() (*Config, error) {
	// Load .env if present (ignore error in production)
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		AppPort:               getEnv("APP_PORT", "8080"),
		LogLevel:              getEnv("LOG_LEVEL", "debug"),
		DatabaseURL:           getEnv("DATABASE_URL", ""),
		JWTSecret:             getEnv("JWT_SECRET", ""),
		BcryptCost:            getEnvInt("BCRYPT_COST", 12),
		MaxBorrowLimit:        getEnvInt("MAX_BORROW_LIMIT", 5),
		LoanPeriodDays:        getEnvInt("LOAN_PERIOD_DAYS", 14),
		RenewalLimit:          getEnvInt("RENEWAL_LIMIT", 2),
		DailyFineRate:         getEnvFloat("DAILY_FINE_RATE", 5),
		MaxReservations:       getEnvInt("MAX_RESERVATIONS", 3),
		ReservationExpiryDays: getEnvInt("RESERVATION_EXPIRY_DAYS", 3),
	}

	cfg.JWTAccessExpiry = getEnvDuration("JWT_ACCESS_EXPIRY", 15*time.Minute)
	cfg.JWTRefreshExpiry = getEnvDuration("JWT_REFRESH_EXPIRY", 168*time.Hour)

	if cfg.DatabaseURL == "" {
		return nil, ErrMissingConfig("DATABASE_URL")
	}
	if cfg.JWTSecret == "" || len(cfg.JWTSecret) < 32 {
		return nil, ErrMissingConfig("JWT_SECRET (must be at least 32 characters)")
	}

	return cfg, nil
}

func NewLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "info":
		lvl = slog.LevelInfo
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return slog.New(handler)
}

type configError string

func (e configError) Error() string { return string(e) }

func ErrMissingConfig(name string) error {
	return configError("missing or invalid config: " + name)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return f
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}