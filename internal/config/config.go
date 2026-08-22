package config

import (
	"flag"
	"fmt"
	"strings"
)

type Config struct {
	Address    string
	Name       string
	MaxSamples int
}

func Default() Config {
	return Config{Address: ":8080", Name: "canopy-signal-archive", MaxSamples: 10000}
}

func Parse(args []string) (Config, error) {
	cfg := Default()
	flags := flag.NewFlagSet("archive", flag.ContinueOnError)
	flags.StringVar(&cfg.Address, "addr", cfg.Address, "listen address")
	flags.StringVar(&cfg.Name, "name", cfg.Name, "service name")
	flags.IntVar(&cfg.MaxSamples, "max-samples", cfg.MaxSamples, "maximum samples per survey")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	cfg.Address = strings.TrimSpace(cfg.Address)
	cfg.Name = strings.TrimSpace(cfg.Name)
	if cfg.Address == "" || cfg.Name == "" {
		return Config{}, fmt.Errorf("address and name are required")
	}
	if cfg.MaxSamples < 1 {
		return Config{}, fmt.Errorf("max samples must be positive")
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if !strings.HasPrefix(c.Address, ":") && !strings.Contains(c.Address, ":") {
		return fmt.Errorf("address must include a port")
	}
	if c.MaxSamples < 1 {
		return fmt.Errorf("max samples must be positive")
	}
	return nil
}
