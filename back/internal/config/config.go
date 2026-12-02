// Package config defines the application configuration and binds it to CLI
// flags and environment variables via scotty.
package config

import (
	"fmt"

	"github.com/heartwilltell/scotty"
)

// Config represents the configuration for the application.
type Config struct {
	Addr     string `flag:"addr" env:"ADDR" default:":8080" usage:"set HTTP listener address"`
	AddrGRPC string `flag:"addr-grpc" env:"ADDR_GRPC" default:":9090" usage:"set gRPC listener address"`

	LogLevel string `flag:"log-level" env:"LOG_LEVEL" default:"info" usage:"set log level"`
	LogJSON  bool   `flag:"log-json" env:"LOG_JSON" default:"false" usage:"set log format to JSON"`
	LogColor bool   `flag:"log-color" env:"LOG_COLOR" default:"true" usage:"set colorful log output. Ignored if -log-json=true"`

	ClerkSecretKey string `flag:"clerk-secret-key" env:"CLERK_SECRET_KEY" usage:"Clerk Backend API secret key"`
	FrontendOrigin string `flag:"frontend-origin" env:"FRONTEND_ORIGIN" default:"http://localhost:4321" usage:"exact browser origin allowed to authenticate"`
}

// Bind binds config to a command.
func Bind(cmd *scotty.Command) error {
	var c Config

	if err := cmd.BindConfig(&c); err != nil {
		return fmt.Errorf("bind config to a command %s: %w", cmd.Name, err)
	}

	return nil
}
