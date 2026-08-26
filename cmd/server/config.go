package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Addr    string
	DataDir string
}

func LoadConfig(args []string) (Config, error) {
	cfg := Config{Addr: "127.0.0.1:8090", DataDir: "data"}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-addr":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("-addr requires a value")
			}
			i++
			cfg.Addr = args[i]
		case "-dir":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("-dir requires a value")
			}
			i++
			cfg.DataDir = args[i]
		default:
			return cfg, fmt.Errorf("unknown argument %s", args[i])
		}
	}
	abs, err := filepath.Abs(cfg.DataDir)
	if err != nil {
		return cfg, err
	}
	cfg.DataDir = abs
	if _, err := os.Stat(cfg.DataDir); os.IsNotExist(err) {
		if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}
