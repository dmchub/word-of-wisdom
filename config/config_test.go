package config

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServerConfig(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		validate func(t *testing.T, cfg *ServerConfig)
	}{
		{
			name:    "default configuration",
			envVars: map[string]string{},
			validate: func(t *testing.T, cfg *ServerConfig) {
				assert.Equal(t, "0.0.0.0:8000", cfg.Addr)
				assert.Equal(t, 15*time.Second, cfg.KeepAlive)
				assert.Equal(t, 10*time.Second, cfg.Deadline)
				assert.Equal(t, uint64(20), cfg.Pow.Complexity)
				assert.Equal(t, "debug", cfg.Logger.Level)
				assert.False(t, cfg.Logger.DisableCaller)
				assert.False(t, cfg.Logger.DisableStacktrace)
			},
		},
		{
			name: "custom configuration",
			envVars: map[string]string{
				"SERVER_ADDR":        "127.0.0.1:9000",
				"SERVER_KEEP_ALIVE":  "30s",
				"SERVER_DEADLINE":    "20s",
				"POW_COMPLEXITY":     "16",
				"LOGGER_LEVEL":       "info",
				"LOGGER_CALLER":      "true",
				"LOGGER_STACKTRACE":  "true",
			},
			validate: func(t *testing.T, cfg *ServerConfig) {
				assert.Equal(t, "127.0.0.1:9000", cfg.Addr)
				assert.Equal(t, 30*time.Second, cfg.KeepAlive)
				assert.Equal(t, 20*time.Second, cfg.Deadline)
				assert.Equal(t, uint64(16), cfg.Pow.Complexity)
				assert.Equal(t, "info", cfg.Logger.Level)
				assert.True(t, cfg.Logger.DisableCaller)
				assert.True(t, cfg.Logger.DisableStacktrace)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer func() {
				// Clean up environment variables
				for k := range tt.envVars {
					os.Unsetenv(k)
				}
			}()

			// Create config
			cfg, err := NewConfig(context.Background(), ServerConfig{})
			require.NoError(t, err)
			require.NotNil(t, cfg)

			// Validate
			tt.validate(t, cfg)
		})
	}
}

func TestNewClientConfig(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		validate func(t *testing.T, cfg *ClientConfig)
	}{
		{
			name:    "default configuration",
			envVars: map[string]string{},
			validate: func(t *testing.T, cfg *ClientConfig) {
				assert.Equal(t, "127.0.0.1:8000", cfg.ServerAddr)
				assert.Equal(t, 100, cfg.RequestCount)
				assert.Equal(t, 15*time.Second, cfg.KeepAlive)
				assert.Equal(t, uint64(20), cfg.Pow.Complexity)
				assert.Equal(t, "debug", cfg.Logger.Level)
			},
		},
		{
			name: "custom configuration",
			envVars: map[string]string{
				"SERVER_ADDR":          "localhost:9000",
				"CLIENT_REQUEST_COUNT": "50",
				"CLIENT_KEEP_ALIVE":    "5s",
				"POW_COMPLEXITY":       "18",
				"LOGGER_LEVEL":         "warn",
			},
			validate: func(t *testing.T, cfg *ClientConfig) {
				assert.Equal(t, "localhost:9000", cfg.ServerAddr)
				assert.Equal(t, 50, cfg.RequestCount)
				assert.Equal(t, 5*time.Second, cfg.KeepAlive)
				assert.Equal(t, uint64(18), cfg.Pow.Complexity)
				assert.Equal(t, "warn", cfg.Logger.Level)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer func() {
				// Clean up environment variables
				for k := range tt.envVars {
					os.Unsetenv(k)
				}
			}()

			// Create config
			cfg, err := NewConfig(context.Background(), ClientConfig{})
			require.NoError(t, err)
			require.NotNil(t, cfg)

			// Validate
			tt.validate(t, cfg)
		})
	}
}

func TestLoggerConfig(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		expected LoggerConfig
	}{
		{
			name:    "default logger config",
			envVars: map[string]string{},
			expected: LoggerConfig{
				DisableCaller:     false,
				DisableStacktrace: false,
				Level:             "debug",
			},
		},
		{
			name: "custom logger config",
			envVars: map[string]string{
				"LOGGER_CALLER":     "true",
				"LOGGER_STACKTRACE": "true",
				"LOGGER_LEVEL":      "error",
			},
			expected: LoggerConfig{
				DisableCaller:     true,
				DisableStacktrace: true,
				Level:             "error",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}
			defer func() {
				for k := range tt.envVars {
					os.Unsetenv(k)
				}
			}()

			// Create config
			cfg, err := NewConfig(context.Background(), ServerConfig{})
			require.NoError(t, err)

			assert.Equal(t, tt.expected.DisableCaller, cfg.Logger.DisableCaller)
			assert.Equal(t, tt.expected.DisableStacktrace, cfg.Logger.DisableStacktrace)
			assert.Equal(t, tt.expected.Level, cfg.Logger.Level)
		})
	}
}

func TestPowConfig(t *testing.T) {
	tests := []struct {
		name       string
		complexity string
		expected   uint64
	}{
		{
			name:       "default complexity",
			complexity: "",
			expected:   20,
		},
		{
			name:       "custom complexity",
			complexity: "24",
			expected:   24,
		},
		{
			name:       "low complexity",
			complexity: "10",
			expected:   10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.complexity != "" {
				os.Setenv("POW_COMPLEXITY", tt.complexity)
			}
			defer os.Unsetenv("POW_COMPLEXITY")

			cfg, err := NewConfig(context.Background(), ServerConfig{})
			require.NoError(t, err)

			assert.Equal(t, tt.expected, cfg.Pow.Complexity)
		})
	}
}

func TestConfigWithContext(t *testing.T) {
	t.Run("config creation with context", func(t *testing.T) {
		ctx := context.Background()
		cfg, err := NewConfig(ctx, ServerConfig{})
		require.NoError(t, err)
		assert.NotNil(t, cfg)
	})

	t.Run("config with canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		// Should still work as envconfig doesn't actively use context
		cfg, err := NewConfig(ctx, ServerConfig{})
		require.NoError(t, err)
		assert.NotNil(t, cfg)
	})
}

func TestDefaultConfigEmbedding(t *testing.T) {
	// Test that both ServerConfig and ClientConfig embed DefaultConfig
	serverCfg := ServerConfig{}
	assert.NotNil(t, serverCfg.Logger)
	assert.NotNil(t, serverCfg.Pow)

	clientCfg := ClientConfig{}
	assert.NotNil(t, clientCfg.Logger)
	assert.NotNil(t, clientCfg.Pow)
}
