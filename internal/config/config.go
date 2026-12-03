package config

import (
	"flag"
	"fmt"
	"log/slog"

	"github.com/sknv/protomock/pkg/config"
)

const (
	_defaultConfigFilePath = "./configs/protomock.yaml"

	_defaultHTTPServerPort  = 8000
	_defaultGRPCServerPort  = 8010
	_defaultDebugServerPort = 8020
)

func FilePathFlag() *string {
	return flag.String("c", _defaultConfigFilePath, "configuration file path")
}

// ----------------------------------------------------------------------------

type LogConfig struct {
	Level slog.Level `yaml:"level" envconfig:"LOG_LEVEL"`
}

type HTTPServerConfig struct {
	Enabled  bool   `yaml:"enabled" envconfig:"HTTP_SERVER_ENABLED"`
	Port     int    `yaml:"port" envconfig:"HTTP_SERVER_PORT"`
	MocksDir string `yaml:"mocksdir" envconfig:"HTTP_SERVER_MOCKSDIR"`
}

type GRPCServerConfig struct {
	Enabled  bool   `yaml:"enabled" envconfig:"GRPC_SERVER_ENABLED"`
	Port     int    `yaml:"port" envconfig:"GRPC_SERVER_PORT"`
	MocksDir string `yaml:"mocksdir" envconfig:"GRPC_SERVER_MOCKSDIR"`
}

type DebugServerConfig struct {
	Port int `yaml:"port" envconfig:"DEBUG_SERVER_PORT"`
}

type Config struct {
	Log         LogConfig         `yaml:"log"`
	HTTPServer  HTTPServerConfig  `yaml:"httpserver"`
	GRPCServer  GRPCServerConfig  `yaml:"grpcserver"`
	DebugServer DebugServerConfig `yaml:"debugserver"`
}

func (c *Config) setDefaults() {
	if c.HTTPServer.Port == 0 {
		c.HTTPServer.Port = _defaultHTTPServerPort
	}

	if c.GRPCServer.Port == 0 {
		c.GRPCServer.Port = _defaultGRPCServerPort
	}

	if c.DebugServer.Port == 0 {
		c.DebugServer.Port = _defaultDebugServerPort
	}
}

func Parse(filePath string) (*Config, error) {
	var cfg Config

	if err := config.Parse(filePath, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	cfg.setDefaults()

	return &cfg, nil
}
