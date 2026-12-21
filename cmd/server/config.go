package main

import (
	"errors"
	"flag"
	"os"
	"time"

	configpkg "github.com/bazueva/goph-keeper/cmd/config"
	"github.com/caarlos0/env/v11"
	"go.uber.org/zap"
)

const (
	defaultAccessTokenTTL  = 15 * time.Minute
	defaultRefreshTokenTTL = 30 * 24 * time.Hour
)

type config struct {
	GRPCAddress     configpkg.ServerAddr `env:"GRPC_ADDRESS"`
	DatabaseDSN     string               `env:"DATABASE_DSN"`
	JWTSecretKey    string               `env:"JWT_SECRET_KEY"`
	AccessTokenTTL  time.Duration        `env:"ACCESS_TOKEN_TTL"`
	RefreshTokenTTL time.Duration        `env:"REFRESH_TOKEN_TTL"`
	TLSCertFile     string               `env:"TLS_CERT_FILE"`
	TLSKeyFile      string               `env:"TLS_KEY_FILE"`

	logger *zap.Logger
}

func readConfig() (config, error) {
	cfg := config{
		GRPCAddress: configpkg.ServerAddr{
			Host: "localhost",
			Port: 50051,
		},
		AccessTokenTTL:  defaultAccessTokenTTL,
		RefreshTokenTTL: defaultRefreshTokenTTL,
		TLSCertFile:     "certs/server.crt",
		TLSKeyFile:      "certs/server.key",
	}

	if err := env.Parse(&cfg); err != nil {
		return config{}, err
	}

	if err := parseFlags(&cfg); err != nil {
		return config{}, err
	}

	if cfg.DatabaseDSN == "" {
		return config{}, errors.New("database DSN is required")
	}

	if cfg.JWTSecretKey == "" {
		return config{}, errors.New("JWT secret key is required")
	}

	return cfg, nil
}

func parseFlags(config *config) error {
	serverFlags := flag.NewFlagSet("", flag.ContinueOnError)

	serverFlags.Var(&config.GRPCAddress, "a", "address grpc server")
	serverFlags.StringVar(&config.DatabaseDSN, "d", config.DatabaseDSN, "database DSN")

	serverFlags.DurationVar(
		&config.AccessTokenTTL,
		"access-token-ttl",
		config.AccessTokenTTL,
		"access token lifetime",
	)

	serverFlags.DurationVar(
		&config.RefreshTokenTTL,
		"refresh-token-ttl",
		config.RefreshTokenTTL,
		"refresh token lifetime",
	)

	serverFlags.StringVar(
		&config.TLSCertFile,
		"tls-cert",
		config.TLSCertFile,
		"TLS certificate file",
	)

	serverFlags.StringVar(
		&config.TLSKeyFile,
		"tls-key",
		config.TLSKeyFile,
		"TLS private key file",
	)

	if len(os.Args) > 1 {
		if err := serverFlags.Parse(os.Args[1:]); err != nil {
			return err
		}
	}

	return nil
}
