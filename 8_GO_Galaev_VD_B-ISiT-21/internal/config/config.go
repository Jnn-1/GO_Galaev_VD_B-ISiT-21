package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Port      string
	DBPath    string
	SecretKey string
}

func loadEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, "\"")

		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
}

func Load() (Config, error) {
	loadEnvFile(".env")

	var c Config
	c.Port = os.Getenv("PORT")
	c.DBPath = os.Getenv("DB_PATH")
	c.SecretKey = os.Getenv("SECRET_KEY")

	if c.Port == "" {
		return c, errors.New("не задана переменная PORT (смотрите .env.example)")
	}
	if c.DBPath == "" {
		return c, errors.New("не задана переменная DB_PATH (смотрите .env.example)")
	}
	if c.SecretKey == "" {
		return c, errors.New("не задана переменная SECRET_KEY (смотрите .env.example)")
	}

	return c, nil
}
