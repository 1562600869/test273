package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, message string, status int) {
	jsonResponse(w, map[string]string{"error": message}, status)
}

func EvaluateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req EvaluationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	flag := GetFlag(req.FlagKey)
	if flag == nil {
		jsonError(w, "Flag not found", http.StatusNotFound)
		return
	}

	result := flag.Evaluate(req.UserID, req.Environment, req.Attributes)
	RecordEvaluation(req.FlagKey, result)

	jsonResponse(w, EvaluationResponse{
		FlagKey: req.FlagKey,
		Enabled: result,
	}, http.StatusOK)
}

func BulkEvaluateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("userId")
	environment := r.URL.Query().Get("environment")

	attributes := make(map[string]string)
	for k, v := range r.URL.Query() {
		if k != "userId" && k != "environment" && len(v) > 0 {
			attributes[k] = v[0]
		}
	}

	results := EvaluateAllFlags(userID, environment, attributes)
	for flagKey, result := range results {
		RecordEvaluation(flagKey, result)
	}

	jsonResponse(w, results, http.StatusOK)
}

func FlagsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		flags := GetAllFlags()
		jsonResponse(w, flags, http.StatusOK)
	case http.MethodPost:
		createFlagHandler(w, r)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func FlagHandler(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/flags/")
	if key == "" {
		jsonError(w, "Flag key is required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		flag := GetFlag(key)
		if flag == nil {
			jsonError(w, "Flag not found", http.StatusNotFound)
			return
		}
		jsonResponse(w, flag, http.StatusOK)
	case http.MethodPut:
		updateFlagHandler(w, r, key)
	case http.MethodDelete:
		deleteFlagHandler(w, r, key)
	default:
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createFlagHandler(w http.ResponseWriter, r *http.Request) {
	var flag FeatureFlag
	if err := json.NewDecoder(r.Body).Decode(&flag); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if flag.Key == "" {
		jsonError(w, "Flag key is required", http.StatusBadRequest)
		return
	}

	if GetFlag(flag.Key) != nil {
		jsonError(w, "Flag already exists", http.StatusConflict)
		return
	}

	config := GetCurrentConfig()
	config.Flags = append(config.Flags, flag)

	operator := r.Header.Get("X-Operator")
	if operator == "" {
		operator = "system"
	}
	record := CreateChangeRecord(operator, "create", flag.Key, flag)

	if err := SaveConfigWithHistory("flags.json", config, record); err != nil {
		jsonError(w, "Failed to save flag", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, flag, http.StatusCreated)
}

func updateFlagHandler(w http.ResponseWriter, r *http.Request, key string) {
	var newFlag FeatureFlag
	if err := json.NewDecoder(r.Body).Decode(&newFlag); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if newFlag.Key != key {
		jsonError(w, "Flag key mismatch", http.StatusBadRequest)
		return
	}

	config := GetCurrentConfig()
	found := false
	var oldFlag FeatureFlag
	for i, f := range config.Flags {
		if f.Key == key {
			oldFlag = f
			config.Flags[i] = newFlag
			found = true
			break
		}
	}

	if !found {
		jsonError(w, "Flag not found", http.StatusNotFound)
		return
	}

	operator := r.Header.Get("X-Operator")
	if operator == "" {
		operator = "system"
	}
	changes := map[string]interface{}{
		"old": oldFlag,
		"new": newFlag,
	}
	record := CreateChangeRecord(operator, "update", key, changes)

	if err := SaveConfigWithHistory("flags.json", config, record); err != nil {
		jsonError(w, "Failed to update flag", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, newFlag, http.StatusOK)
}

func deleteFlagHandler(w http.ResponseWriter, r *http.Request, key string) {
	config := GetCurrentConfig()
	found := false
	var deletedFlag FeatureFlag
	for i, f := range config.Flags {
		if f.Key == key {
			deletedFlag = f
			config.Flags = append(config.Flags[:i], config.Flags[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		jsonError(w, "Flag not found", http.StatusNotFound)
		return
	}

	operator := r.Header.Get("X-Operator")
	if operator == "" {
		operator = "system"
	}
	record := CreateChangeRecord(operator, "delete", key, deletedFlag)

	if err := SaveConfigWithHistory("flags.json", config, record); err != nil {
		jsonError(w, "Failed to delete flag", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func HistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	history := GetHistory()
	jsonResponse(w, history, http.StatusOK)
}

func StatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	stats := CalculateStats()
	jsonResponse(w, stats, http.StatusOK)
}
