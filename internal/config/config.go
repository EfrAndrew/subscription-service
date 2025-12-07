package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logger   LoggerConfig
}

type ServerConfig struct {
	Port int
	Host string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type LoggerConfig struct {
	Level string
}

func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	
	// Установка значений по умолчанию
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("logger.level", "info")
	
	// Чтение из переменных окружения
	viper.AutomaticEnv()
	
	// Приоритет: env переменные с префиксом
	viper.SetEnvPrefix("APP")
	
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("Config file not found, using environment variables")
		} else {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}
	
	// Загружаем переменные окружения напрямую, если есть
	if port := os.Getenv("APP_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			viper.Set("server.port", p)
		}
	}
	
	if dbPort := os.Getenv("APP_DB_PORT"); dbPort != "" {
		if p, err := strconv.Atoi(dbPort); err == nil {
			viper.Set("database.port", p)
		}
	}
	
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}
	
	return &config, nil
}