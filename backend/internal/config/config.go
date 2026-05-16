package config

import (
	"encoding/json"
	"os"
	"sync"
)

type Config struct {
	UDP6011Port     int    `json:"udp_6011_port"`
	UDP6012Port     int    `json:"udp_6012_port"`
	MaxFileSizeMB   int    `json:"max_file_size_mb"`
	MaxIPCount      int    `json:"max_ip_count"`
	FilePrefix      string `json:"file_prefix"`
	StorageDir      string `json:"storage_dir"`
	MaxFilesPerIP  int    `json:"max_files_per_ip"`
}

var (
	GlobalConfig *Config
	configLock   sync.RWMutex
	configPath   = "config.json"
)

func LoadConfig() error {
	configLock.Lock()
	defer configLock.Unlock()

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		GlobalConfig = &Config{
			UDP6011Port:    6011,
			UDP6012Port:    6012,
			MaxFileSizeMB:  1,
			MaxIPCount:     10,
			FilePrefix:     "DATA",
			StorageDir:     "recordings",
			MaxFilesPerIP:  100,
		}
		return SaveConfigInternal()
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, &GlobalConfig)
}

func SaveConfig(cfg *Config) error {
	configLock.Lock()
	defer configLock.Unlock()
	GlobalConfig = cfg
	return SaveConfigInternal()
}

func SaveConfigInternal() error {
	data, err := json.MarshalIndent(GlobalConfig, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0644)
}

func GetConfig() *Config {
	configLock.RLock()
	defer configLock.RUnlock()
	return GlobalConfig
}
