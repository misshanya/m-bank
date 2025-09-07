package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	HttpSrv  httpServer
	Postgres postgres
	Valkey   valkey
	Tokens   tokenParams
	Hasher   hasher
}

type httpServer struct {
	Addr string `env:"SERVER_ADDR" env-default:":8080"`
}

type postgres struct {
	URL string `env:"POSTGRES_URL" env-required:"true"`
}

type valkey struct {
	Addr     string `env:"VALKEY_ADDR" env-required:"true"`
	Password string `env:"VALKEY_PASSWORD" env-required:"true"`
}

type tokenParams struct {
	AccessTTL  time.Duration `env:"ACCESS_TOKEN_TTL" env-default:"5m"`
	RefreshTTL time.Duration `env:"REFRESH_TOKEN_TTL" env-default:"1h"`
	Size       int           `env:"TOKEN_SIZE" env-default:"32"`
}

type hasher struct {
	Cost int `env:"HASH_COST" env-default:"8"`
}

func NewConfig() (*Config, error) {
	var cfg Config

	// Read .env file
	// If failed to read file, will try ReadEnv
	if err := cleanenv.ReadConfig(".env", &cfg); err == nil {
		return &cfg, nil
	}

	// Read env
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
