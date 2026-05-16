package main

import (
	"flag"
	"log"
	"net/http"
	"os"
)

func main() {
	configPath := flag.String("config", "flags.json", "Path to configuration file")
	port := flag.String("port", "8080", "Server port")
	flag.Parse()

	if _, err := os.Stat(*configPath); os.IsNotExist(err) {
		log.Printf("Config file %s not found, creating default config...", *configPath)
		if err := createDefaultConfig(*configPath); err != nil {
			log.Fatalf("Failed to create default config: %v", err)
		}
	}

	if err := LoadConfig(*configPath); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	go WatchConfig(*configPath)

	http.HandleFunc("/evaluate", EvaluateHandler)
	http.HandleFunc("/flags/bulk", BulkEvaluateHandler)
	http.HandleFunc("/flags", FlagsHandler)
	http.HandleFunc("/flags/", FlagHandler)
	http.HandleFunc("/history", HistoryHandler)
	http.HandleFunc("/stats", StatsHandler)

	log.Printf("Feature flag service starting on :%s", *port)
	log.Printf("Config file: %s", *configPath)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}

func createDefaultConfig(path string) error {
	defaultConfig := Config{
		Flags:    []FeatureFlag{},
		History:  []ChangeRecord{},
	}
	return saveConfig(path, defaultConfig)
}
