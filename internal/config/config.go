package config

import (
	"approval-system/shared/helper"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
}

type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int
	MinConns int
}

type RedisConfig struct {
	Host           string
	Port           string
	Password       string
	DB             int
	PoolSize       int
	IdempotencyTTL time.Duration
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         helper.GetEnv("SERVER_HOST", "0.0.0.0"),
			Port:         helper.GetEnv("SERVER_PORT", "3000"),
			ReadTimeout:  helper.GetDurationEnv("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: helper.GetDurationEnv("SERVER_WRITE_TIMEOUT", 10*time.Second),
		},
		Database: DatabaseConfig{
			Host:     helper.GetEnv("DB_HOST", "localhost"),
			Port:     helper.GetEnv("DB_PORT", "5432"),
			User:     helper.GetEnv("DB_USER", "postgres"),
			Password: helper.GetEnv("DB_PASSWORD", "postgres"),
			DBName:   helper.GetEnv("DB_NAME", "approval_system"),
			SSLMode:  helper.GetEnv("DB_SSL_MODE", "disable"),
			MaxConns: helper.GetIntEnv("DB_MAX_CONNS", 10),
			MinConns: helper.GetIntEnv("DB_MIN_CONNS", 2),
		},
		Redis: RedisConfig{
			Host:           helper.GetEnv("REDIS_HOST", "localhost"),
			Port:           helper.GetEnv("REDIS_PORT", "6379"),
			Password:       helper.GetEnv("REDIS_PASSWORD", ""),
			DB:             helper.GetIntEnv("REDIS_DB", 0),
			PoolSize:       helper.GetIntEnv("REDIS_POOL_SIZE", 10),
			IdempotencyTTL: helper.GetDurationEnv("IDEMPOTENCY_TTL", 24*time.Hour),
		},
	}
}

func (d *DatabaseConfig) GetDSN() string {
	return "host=" + d.Host +
		" port=" + d.Port +
		" user=" + d.User +
		" password=" + d.Password +
		" dbname=" + d.DBName +
		" sslmode=" + d.SSLMode
}

func (r *RedisConfig) GetAddr() string {
	return r.Host + ":" + r.Port
}

func (s *ServerConfig) GetServerAddr() string {
	return s.Host + ":" + s.Port
}
