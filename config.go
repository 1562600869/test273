package main

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"
)

type Config struct {
	Flags   []FeatureFlag  `json:"flags"`
	History []ChangeRecord `json:"history,omitempty"`
}

var (
	currentConfig Config
	configMutex   sync.RWMutex
	statsMutex    sync.RWMutex
	flagStats     = make(map[string]FlagStats)
)

func LoadConfig(path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Failed to read config file, keeping old config: %v", err)
		return err
	}

	var config Config
	if err := json.Unmarshal(file, &config); err != nil {
		log.Printf("Failed to parse config file, keeping old config: %v", err)
		return err
	}

	configMutex.Lock()
	currentConfig = config
	configMutex.Unlock()

	log.Println("Configuration loaded successfully")
	return nil
}

func saveConfig(path string, config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func WatchConfig(path string) {
	var lastModTime time.Time
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		stat, err := os.Stat(path)
		if err != nil {
			log.Printf("Error checking config file: %v", err)
			continue
		}

		if stat.ModTime().After(lastModTime) {
			if !lastModTime.IsZero() {
				log.Println("Config file changed, waiting 200ms before reloading...")
				time.Sleep(200 * time.Millisecond)
				LoadConfig(path)
			}
			lastModTime = stat.ModTime()
		}
	}
}

func SaveConfigWithHistory(path string, config Config, record ChangeRecord) error {
	configMutex.Lock()
	config.History = append([]ChangeRecord{record}, config.History...)
	if len(config.History) > 100 {
		config.History = config.History[:100]
	}
	currentConfig = config
	configMutex.Unlock()

	return saveConfig(path, config)
}

func GetCurrentConfig() Config {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return currentConfig
}
