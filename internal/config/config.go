package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Email    EmailConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URI  string
	Name string
}

type JWTConfig struct {
	Secret string
}

type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}

func Load() (*Config, error) {
	godotenv.Load()

	config := &Config{
		Server: ServerConfig{
			Port: getEnvOrDefault("SERVER_PORT", "8000"),
		},
		Database: DatabaseConfig{
			URI:  getEnvOrDefault("MONGODB_URI", "mongodb://127.0.0.1:27017/auth"),
			Name: getEnvOrDefault("DATABASE_NAME", "auth_demo"),
		},
		JWT: JWTConfig{
			Secret: getEnvOrDefault("JWT_SECRET", "SECRET_KEY"),
		},
		Email: EmailConfig{
			Host:     getEnvOrDefault("EMAIL_HOST", "smtp.gmail.com"),
			Port:     getEnvOrDefault("EMAIL_PORT", "587"),
			Username: getEnvOrDefault("EMAIL_USER", ""),
			Password: getEnvOrDefault("EMAIL_PASSWORD", ""),
		},
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
