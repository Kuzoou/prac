package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config хранит конфигурацию приложения
type Config struct {
	Port    int
	DBPath  string
	EnvMode string
}

// LoadConfig загружает конфигурацию из .env файла и переменных окружения
func LoadConfig() *Config {
	// Загружаем .env файл
	err := godotenv.Load()
	if err != nil {
		log.Println("Файл .env не обнаружен. Используются переменные окружения")
	}

	config := &Config{
		Port:    getEnvAsInt("Порт", 8080),
		DBPath:  getEnv("Путь базы данных", "./library.db"),
		EnvMode: getEnv("ENV_MODE", "development"),
	}

	return config
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
