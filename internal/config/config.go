package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Services struct {
	Master string `json:"master"`
	Caves  string `json:"caves"`
	Update string `json:"update"`
}

type Config struct {
	DataDir     string   `json:"data_dir"`
	ClusterName string   `json:"cluster_name"`
	ClusterDir  string   `json:"cluster_dir"`
	MasterPipe  string   `json:"master_pipe"`
	CavesPipe   string   `json:"caves_pipe"`
	BackupDir   string   `json:"backup_dir"`
	Services    Services `json:"services"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}
