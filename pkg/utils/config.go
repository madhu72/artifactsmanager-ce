package utils

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Storage    StorageConfig    `yaml:"storage"`
	JWT        JWTConfig        `yaml:"jwt"`
	CORS       CORSConfig       `yaml:"cors"`
	Blockchain BlockchainConfig `yaml:"blockchain"`
	Search     SearchConfig     `yaml:"search"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
	Env  string `yaml:"env"`
}

type DatabaseConfig struct {
	BadgerPath string `yaml:"badger_path"`
}

type StorageConfig struct {
	FilePath      string `yaml:"file_path"`
	MaxFileSize   int64  `yaml:"max_file_size"`
	MaxFileSizeMB int64  `yaml:"max_file_size_mb"`
}

type JWTConfig struct {
	Secret            string `yaml:"secret"`
	Expiration        string `yaml:"expiration"`
	RefreshExpiration string `yaml:"refresh_expiration"`
}

type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
}

type BlockchainConfig struct {
	Difficulty    int  `yaml:"difficulty"`
	EnableMining  bool `yaml:"enable_mining"`
}

type SearchConfig struct {
	IndexPath string `yaml:"index_path"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Override with environment variables if present
	if port := os.Getenv("PORT"); port != "" {
		config.Server.Port = port
	}
	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		config.JWT.Secret = jwtSecret
	}
	if badgerPath := os.Getenv("BADGER_PATH"); badgerPath != "" {
		config.Database.BadgerPath = badgerPath
	}

	return &config, nil
}

func (c *JWTConfig) GetExpirationDuration() (time.Duration, error) {
	return time.ParseDuration(c.Expiration)
}

func (c *JWTConfig) GetRefreshExpirationDuration() (time.Duration, error) {
	return time.ParseDuration(c.RefreshExpiration)
}
