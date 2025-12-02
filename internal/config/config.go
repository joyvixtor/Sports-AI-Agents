package config

import (
	"os"
)

type Config struct {
	Port              string
	GoogleAPIKey      string
	GoogleAPIModel    string
	GoogleAPILocation string
	GoogleAPIProject  string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:              os.Getenv("PORT"),
		GoogleAPIKey:      os.Getenv("GOOGLE_API_KEY"),
		GoogleAPIModel:    os.Getenv("GOOGLE_APPLICATION_GEMINI_MODEL"),
		GoogleAPILocation: os.Getenv("GOOGLE_APPLICATION_LOCATION"),
		GoogleAPIProject:  os.Getenv("GOOGLE_APPLICATION_PROJECT"),
	}

	return cfg, nil
}
