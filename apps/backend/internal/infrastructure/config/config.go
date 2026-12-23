package config

import (
	"flag"
	"fmt"
	"io"
	"strconv"
)

const (
	DefaultPort         = 4317
	DefaultDatabasePath = "visual-coordinator.db"
)

type Config struct {
	Port         int
	DatabasePath string
}

// Load resolves configuration from environment variables and command-line
// arguments. Flag args take precedence over PORT; DATABASE_PATH falls back to
// the local default.
func Load(args []string, lookupEnv func(string) string) (Config, error) {
	if lookupEnv == nil {
		lookupEnv = func(string) string { return "" }
	}
	port := DefaultPort
	if raw := lookupEnv("PORT"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %q", raw)
		}
		port = parsed
	}
	flags := flag.NewFlagSet("backend", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	portFlag := flags.Int("port", port, "HTTP port")
	if err := flags.Parse(args); err != nil {
		return Config{}, fmt.Errorf("parse flags: %w", err)
	}
	port = *portFlag
	if port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid port %d", port)
	}
	databasePath := lookupEnv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = DefaultDatabasePath
	}
	return Config{Port: port, DatabasePath: databasePath}, nil
}
