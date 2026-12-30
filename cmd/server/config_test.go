package main

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestReadConfig(t *testing.T) {
	t.Run("default_values", func(t *testing.T) {
		resetConfig(t)

		dsn := "postgres://localhost:5432/gophkeeper"
		secretKey := "test-secret-key"

		t.Setenv("DATABASE_DSN", dsn)
		t.Setenv("JWT_SECRET_KEY", secretKey)

		cfg, err := readConfig()

		require.NoError(t, err)
		require.Equal(t, "localhost", cfg.GRPCAddress.Host)
		require.EqualValues(t, 50051, cfg.GRPCAddress.Port)
		require.Equal(t, dsn, cfg.DatabaseDSN)
		require.Equal(t, secretKey, cfg.JWTSecretKey)
		require.Equal(t, 15*time.Minute, cfg.AccessTokenTTL)
		require.Equal(t, 30*24*time.Hour, cfg.RefreshTokenTTL)
		require.Equal(t, "certs/server.crt", cfg.TLSCertFile)
		require.Equal(t, "certs/server.key", cfg.TLSKeyFile)
	})

	t.Run("flags", func(t *testing.T) {
		resetConfig(t)

		dsn := "postgres://localhost:5432/gophkeeper"
		secretKey := "test-secret-key"

		t.Setenv("JWT_SECRET_KEY", secretKey)

		os.Args = []string{
			"server",
			"-a", "localhost:50052",
			"-d", dsn,
			"-access-token-ttl", "20m",
			"-refresh-token-ttl", "48h",
			"-tls-cert", "custom/server.crt",
			"-tls-key", "custom/server.key",
		}

		cfg, err := readConfig()

		require.NoError(t, err)
		require.Equal(t, "localhost", cfg.GRPCAddress.Host)
		require.EqualValues(t, 50052, cfg.GRPCAddress.Port)
		require.Equal(t, dsn, cfg.DatabaseDSN)
		require.Equal(t, secretKey, cfg.JWTSecretKey)
		require.Equal(t, 20*time.Minute, cfg.AccessTokenTTL)
		require.Equal(t, 48*time.Hour, cfg.RefreshTokenTTL)
		require.Equal(t, "custom/server.crt", cfg.TLSCertFile)
		require.Equal(t, "custom/server.key", cfg.TLSKeyFile)
	})

	t.Run("environment", func(t *testing.T) {
		resetConfig(t)

		dsn := "postgres://localhost:5432/gophkeeper"
		secretKey := "test-secret-key"

		t.Setenv("GRPC_ADDRESS", "localhost:50053")
		t.Setenv("DATABASE_DSN", dsn)
		t.Setenv("JWT_SECRET_KEY", secretKey)
		t.Setenv("ACCESS_TOKEN_TTL", "30m")
		t.Setenv("REFRESH_TOKEN_TTL", "72h")
		t.Setenv("TLS_CERT_FILE", "env/server.crt")
		t.Setenv("TLS_KEY_FILE", "env/server.key")

		cfg, err := readConfig()

		require.NoError(t, err)
		require.Equal(t, "localhost", cfg.GRPCAddress.Host)
		require.EqualValues(t, 50053, cfg.GRPCAddress.Port)
		require.Equal(t, dsn, cfg.DatabaseDSN)
		require.Equal(t, secretKey, cfg.JWTSecretKey)
		require.Equal(t, 30*time.Minute, cfg.AccessTokenTTL)
		require.Equal(t, 72*time.Hour, cfg.RefreshTokenTTL)
		require.Equal(t, "env/server.crt", cfg.TLSCertFile)
		require.Equal(t, "env/server.key", cfg.TLSKeyFile)
	})

	t.Run("flags_priority", func(t *testing.T) {
		resetConfig(t)

		flagDSN := "postgres://localhost:5432/flag_db"
		envDSN := "postgres://localhost:5432/env_db"
		secretKey := "test-secret-key"

		os.Args = []string{
			"server",
			"-a", "localhost:50052",
			"-d", flagDSN,
			"-access-token-ttl", "20m",
			"-refresh-token-ttl", "48h",
			"-tls-cert", "flag/server.crt",
			"-tls-key", "flag/server.key",
		}

		t.Setenv("GRPC_ADDRESS", "localhost:50053")
		t.Setenv("DATABASE_DSN", envDSN)
		t.Setenv("JWT_SECRET_KEY", secretKey)
		t.Setenv("ACCESS_TOKEN_TTL", "30m")
		t.Setenv("REFRESH_TOKEN_TTL", "72h")
		t.Setenv("TLS_CERT_FILE", "env/server.crt")
		t.Setenv("TLS_KEY_FILE", "env/server.key")

		cfg, err := readConfig()

		require.NoError(t, err)
		require.Equal(t, "localhost", cfg.GRPCAddress.Host)
		require.EqualValues(t, 50052, cfg.GRPCAddress.Port)
		require.Equal(t, flagDSN, cfg.DatabaseDSN)
		require.Equal(t, secretKey, cfg.JWTSecretKey)
		require.Equal(t, 20*time.Minute, cfg.AccessTokenTTL)
		require.Equal(t, 48*time.Hour, cfg.RefreshTokenTTL)
		require.Equal(t, "flag/server.crt", cfg.TLSCertFile)
		require.Equal(t, "flag/server.key", cfg.TLSKeyFile)
	})

	t.Run("missing_database_dsn", func(t *testing.T) {
		resetConfig(t)

		t.Setenv("JWT_SECRET_KEY", "test-secret-key")

		cfg, err := readConfig()

		require.EqualError(t, err, "database DSN is required")
		require.Zero(t, cfg)
	})

	t.Run("missing_jwt_secret_key", func(t *testing.T) {
		resetConfig(t)

		t.Setenv(
			"DATABASE_DSN",
			"postgres://localhost:5432/gophkeeper",
		)

		cfg, err := readConfig()

		require.EqualError(t, err, "JWT secret key is required")
		require.Zero(t, cfg)
	})

	t.Run("invalid_flag", func(t *testing.T) {
		resetConfig(t)

		os.Args = []string{
			"server",
			"-access-token-ttl", "invalid",
		}

		cfg, err := readConfig()

		require.Error(t, err)
		require.ErrorContains(t, err, "access-token-ttl")
		require.Zero(t, cfg)
	})

	t.Run("invalid_environment", func(t *testing.T) {
		resetConfig(t)

		t.Setenv("ACCESS_TOKEN_TTL", "invalid")

		cfg, err := readConfig()

		require.Error(t, err)
		require.ErrorContains(t, err, "AccessTokenTTL")
		require.Zero(t, cfg)
	})
}

func TestReadConfigFileStorageDir(t *testing.T) {
	tests := []struct {
		name        string
		envValue    string
		args        []string
		expectedDir string
		expectedErr string
	}{
		{
			name:        "default value",
			expectedDir: "data/files",
		},
		{
			name:        "environment",
			envValue:    "storage/env",
			expectedDir: "storage/env",
		},
		{
			name:        "flag",
			args:        []string{"-file-storage-dir", "storage/flag"},
			expectedDir: "storage/flag",
		},
		{
			name:        "flag priority",
			envValue:    "storage/env",
			args:        []string{"-file-storage-dir", "storage/flag"},
			expectedDir: "storage/flag",
		},
		{
			name:        "empty directory",
			args:        []string{"-file-storage-dir", ""},
			expectedErr: "file storage directory is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfig(t)

			t.Setenv("DATABASE_DSN", "postgres://localhost:5432/gophkeeper")
			t.Setenv("JWT_SECRET_KEY", "test-secret-key")

			if tt.envValue != "" {
				t.Setenv("FILE_STORAGE_DIR", tt.envValue)
			}

			os.Args = append([]string{"server"}, tt.args...)

			cfg, err := readConfig()

			if tt.expectedErr != "" {
				require.EqualError(t, err, tt.expectedErr)
				require.Zero(t, cfg)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expectedDir, cfg.FileStorageDir)
		})
	}
}

func resetConfig(t *testing.T) {
	t.Helper()

	originalArgs := os.Args
	os.Args = []string{"server"}

	t.Cleanup(func() {
		os.Args = originalArgs
	})

	envKeys := []string{
		"GRPC_ADDRESS",
		"DATABASE_DSN",
		"JWT_SECRET_KEY",
		"ACCESS_TOKEN_TTL",
		"REFRESH_TOKEN_TTL",
		"FILE_STORAGE_DIR",
	}

	for _, key := range envKeys {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}
