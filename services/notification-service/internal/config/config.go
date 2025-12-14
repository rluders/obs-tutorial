package config

import (
	"fmt"

	"github.com/nil-go/konf"
	"github.com/nil-go/konf/provider/env"
)

type Config struct {
	ServiceName string `konf:"service_name"`
	NATS        NATS   `konf:"nats"`
}

type NATS struct {
	URL string `konf:"url"`
}

func LoadConfig(servicePrefix string) (Config, error) {
	cfg := Config{
		ServiceName: servicePrefix,
		NATS: NATS{
			URL: "nats://127.0.0.1:4222",
		},
	}

	k := konf.New()

	if err := k.Load(env.New(env.WithPrefix(servicePrefix))); err != nil {
		return Config{}, fmt.Errorf("load env: %w", err)
	}

	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}
