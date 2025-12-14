package config

import (
	"fmt"

	"github.com/nil-go/konf"
	"github.com/nil-go/konf/provider/env"
)

type Config struct {
	ServiceName string `konf:"service_name"`
	HTTP        HTTP   `konf:"http"`
	NATS        NATS   `konf:"nats"`
}

type HTTP struct {
	Addr string `konf:"addr"`
}

type NATS struct {
	URL string `konf:"url"`
}

func LoadConfig(servicePrefix string) (Config, error) {
	// 1. Defaults (your old envOrDefault, but typed and explicit)
	cfg := Config{
		ServiceName: servicePrefix,
		HTTP: HTTP{
			Addr: "127.0.0.1:8080",
		},
		NATS: NATS{
			URL: "nats://127.0.0.1:4222",
		},
	}

	// 2. ALWAYS create config via constructor
	k := konf.New()

	// 3. Load ENV provider
	if err := k.Load(env.New(env.WithPrefix(servicePrefix))); err != nil {
		return Config{}, fmt.Errorf("load env: %w", err)
	}

	// 4. Unmarshal from root
	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}
