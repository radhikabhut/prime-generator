package config

import "github.com/caarlos0/env/v10"

type AppConfig struct {
	Port         int    `env:"SERVER_PORT" envDefault:"8080"`
	SqliteDBPath string `env:"SQLITE_DB_PATH" envDefault:"primes.db"`
}

func LoadConfig() (*AppConfig, error) {
	var config AppConfig
	err := env.Parse(&config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
