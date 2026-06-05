package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server    ServerConfig
	Redis     RedisConfig
	MongoDB   MongoDBConfig
	Collision CollisionConfig
}

type ServerConfig struct {
	Port string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type MongoDBConfig struct {
	URI        string
	Database   string
	Collection string
}

type CollisionConfig struct {
	SafetyDistanceMeters float64
	GridCellSizeMeters   float64
	MaxDronesPerCell     int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		MongoDB: MongoDBConfig{
			URI:        getEnv("MONGODB_URI", "mongodb://localhost:27017"),
			Database:   getEnv("MONGODB_DATABASE", "drone_db"),
			Collection: getEnv("MONGODB_COLLECTION", "telemetry_history"),
		},
		Collision: CollisionConfig{
			SafetyDistanceMeters: getEnvFloat("SAFETY_DISTANCE_METERS", 5.0),
			GridCellSizeMeters:   getEnvFloat("GRID_CELL_SIZE_METERS", 10.0),
			MaxDronesPerCell:     getEnvInt("MAX_DRONES_PER_CELL", 10),
		},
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

func getEnvFloat(key string, defaultValue float64) float64 {
	if value, exists := os.LookupEnv(key); exists {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}
