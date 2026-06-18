package config

import (
	"fmt"
	"net"
	"net/url"
	"subscribe-service/internal/logger"
	"subscribe-service/pkg/system"
	"time"
)

type HTTPConfig struct {
	Port int
}

func loadHTTPConfig() (HTTPConfig, error) {
	port, err := system.GetIntEnv("HTTP_PORT", 8080)
	if err != nil {
		return HTTPConfig{}, err
	}

	if port <= 0 || port > 65535 {
		return HTTPConfig{}, fmt.Errorf("HTTP_PORT must be between 1 and 65535")
	}

	return HTTPConfig{
		Port: port,
	}, nil
}

type DBConfig struct {
	User              string
	Password          string
	DBName            string
	Port              string
	Host              string
	SSLMode           string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
}

func loadDBConfig() (DBConfig, error) {
	emptyConfig := DBConfig{}
	postgresUser, err := system.RequireEnv("POSTGRES_USER")
	if err != nil {
		return emptyConfig, err
	}
	postgresPassword, err := system.RequireEnv("POSTGRES_PASSWORD")
	if err != nil {
		return emptyConfig, err
	}
	postgresDB, err := system.RequireEnv("POSTGRES_DB")
	if err != nil {
		return emptyConfig, err
	}
	postgresPort := system.GetEnv("POSTGRES_PORT", "5432")
	postgresHost := system.GetEnv("POSTGRES_HOST", "localhost")
	sslMode := system.GetEnv("POSTGRES_SSL_MODE", "disable")

	maxConns, err := system.GetIntEnv("POSTGRES_MAX_CONNS", 10)
	if err != nil {
		return emptyConfig, err
	}

	minConns, err := system.GetIntEnv("POSTGRES_MIN_CONNS", 2)
	if err != nil {
		return emptyConfig, err
	}

	if minConns > maxConns {
		return emptyConfig, fmt.Errorf("POSTGRES_MIN_CONNS cannot be greater than POSTGRES_MAX_CONNS")
	}

	if maxConns <= 0 {
		return emptyConfig, fmt.Errorf("POSTGRES_MAX_CONNS must be greater than 0")
	}

	maxConnLifetime, err := system.GetDurationEnv("POSTGRES_MAX_CONN_LIFETIME", time.Hour)
	if err != nil {
		return emptyConfig, err
	}

	maxConnIdleTime, err := system.GetDurationEnv("POSTGRES_MAX_CONN_IDLE_TIME", 30*time.Minute)
	if err != nil {
		return emptyConfig, err
	}

	healthCheckPeriod, err := system.GetDurationEnv("POSTGRES_HEALTH_CHECK_PERIOD", time.Minute)
	if err != nil {
		return emptyConfig, err
	}

	return DBConfig{
		User:              postgresUser,
		Password:          postgresPassword,
		DBName:            postgresDB,
		Port:              postgresPort,
		Host:              postgresHost,
		SSLMode:           sslMode,
		MaxConns:          int32(maxConns),
		MinConns:          int32(minConns),
		MaxConnLifetime:   maxConnLifetime,
		MaxConnIdleTime:   maxConnIdleTime,
		HealthCheckPeriod: healthCheckPeriod,
	}, nil
}

func (c DBConfig) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   c.DBName,
		RawQuery: url.Values{
			"sslmode": []string{c.SSLMode},
		}.Encode(),
	}
	return u.String()
}

type LogConfig struct {
	Level string
}

func loadLogConfig() (LogConfig, error) {
	level := system.GetEnv("LOG_LEVEL", "info")
	if err := logger.SetGlobalLevel(level); err != nil {
		return LogConfig{}, fmt.Errorf("invalid LOG_LEVEL: %w", err)
	}
	return LogConfig{Level: level}, nil
}

type Config struct {
	HTTP HTTPConfig
	DB   DBConfig
	Log  LogConfig
}

func Load() (*Config, error) {
	dbConfig, err := loadDBConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load DB config: %w", err)
	}

	httpConfig, err := loadHTTPConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load HTTP config: %w", err)
	}

	logConfig, err := loadLogConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load Log config: %w", err)
	}

	return &Config{DB: dbConfig, HTTP: httpConfig, Log: logConfig}, nil
}
