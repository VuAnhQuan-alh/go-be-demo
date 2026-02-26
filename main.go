package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/johnathan/backend-demo/internal/handlers"
	"github.com/johnathan/backend-demo/internal/server"
	"github.com/johnathan/backend-demo/internal/store"
)

type Config struct {
	Address string
}

func main() {
	log.Println("Started server")
	cfg, err := loadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	todoStore := store.New()
	handler := handlers.New(todoStore)

	srv := server.New(cfg.Address, handler.Routes())
	if err := srv.Start(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func loadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	cfg := Config{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch strings.ToLower(key) {
		case "address":
			cfg.Address = value
		}
	}

	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	if cfg.Address == "" {
		return Config{}, errors.New("address not configured")
	}

	return cfg, nil
}
