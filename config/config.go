package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort string

	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresSSLMode  string

	InfluxDBGRPCHost string
	InfluxDBGRPCPort string
	InfluxDBOrg      string
	InfluxDBBucket   string

	RedisHost      string
	RedisPort      string
	RedisPassword  string
	RedisDB        int
	CacheTTLSeconds int
	CacheEnabled   bool

	CircuitBreakerTimeoutMS      int
	CircuitBreakerThreshold      int
	CircuitBreakerResetTimeoutMS int
	CircuitBreakerEnabled        bool

	LogLevel string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	return &Config{
		HTTPPort:         getEnv("HTTP_PORT", "8080"),
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:     getEnv("POSTGRES_USER", "postgres"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "postgres"),
		PostgresDB:       getEnv("POSTGRES_DB", "influxql_proxy"),
		PostgresSSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
		InfluxDBGRPCHost: getEnv("INFLUXDB_GRPC_HOST", "localhost"),
		InfluxDBGRPCPort: getEnv("INFLUXDB_GRPC_PORT", "8089"),
		InfluxDBOrg:      getEnv("INFLUXDB_ORG", "default"),
		InfluxDBBucket:   getEnv("INFLUXDB_BUCKET", "default"),
		RedisHost:        getEnv("REDIS_HOST", "localhost"),
		RedisPort:        getEnv("REDIS_PORT", "6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", ""),
		RedisDB:          getEnvInt("REDIS_DB", 0),
		CacheTTLSeconds:  getEnvInt("CACHE_TTL_SECONDS", 30),
		CacheEnabled:     getEnvBool("CACHE_ENABLED", true),
		CircuitBreakerTimeoutMS:      getEnvInt("CIRCUIT_BREAKER_TIMEOUT_MS", 2000),
		CircuitBreakerThreshold:      getEnvInt("CIRCUIT_BREAKER_THRESHOLD", 5),
		CircuitBreakerResetTimeoutMS: getEnvInt("CIRCUIT_BREAKER_RESET_TIMEOUT_MS", 30000),
		CircuitBreakerEnabled:        getEnvBool("CIRCUIT_BREAKER_ENABLED", true),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
