package main

import (
	"time"
)

type ChangeRecord struct {
	Timestamp string      `json:"timestamp"`
	Operator  string      `json:"operator"`
	Action    string      `json:"action"`
	FlagKey   string      `json:"flagKey"`
	Changes   interface{} `json:"changes"`
}

func CreateChangeRecord(operator, action, flagKey string, changes interface{}) ChangeRecord {
	return ChangeRecord{
		Timestamp: time.Now().Format(time.RFC3339),
		Operator:  operator,
		Action:    action,
		FlagKey:   flagKey,
		Changes:   changes,
	}
}

func GetHistory() []ChangeRecord {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return currentConfig.History
}
