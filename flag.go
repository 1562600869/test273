package main

import (
	"hash/fnv"
	"strconv"
	"strings"
)

type Rule struct {
	Type          string            `json:"type"`
	Operator      string            `json:"operator,omitempty"`
	UserIDs       []string          `json:"userIds,omitempty"`
	Percentage    int               `json:"percentage,omitempty"`
	Environments  []string          `json:"environments,omitempty"`
	Attributes    map[string]string `json:"attributes,omitempty"`
}

type FeatureFlag struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Enabled      bool   `json:"enabled"`
	DefaultValue bool   `json:"defaultValue"`
	Rules        []Rule `json:"rules"`
}

type EvaluationRequest struct {
	FlagKey    string            `json:"flagKey"`
	UserID     string            `json:"userId"`
	Environment string           `json:"environment,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type EvaluationResponse struct {
	FlagKey string `json:"flagKey"`
	Enabled bool   `json:"enabled"`
}

func (ff *FeatureFlag) Evaluate(userID, environment string, attributes map[string]string) bool {
	if !ff.Enabled {
		return ff.DefaultValue
	}

	for _, rule := range ff.Rules {
		if rule.Matches(userID, ff.Key, environment, attributes) {
			return true
		}
	}

	return ff.DefaultValue
}

func (r *Rule) Matches(userID, flagKey, environment string, attributes map[string]string) bool {
	operator := strings.ToUpper(r.Operator)
	if operator == "" {
		operator = "OR"
	}

	switch r.Type {
	case "userId":
		return r.matchUserID(userID)
	case "percentage":
		return r.matchPercentage(userID, flagKey)
	case "environment":
		return r.matchEnvironment(environment)
	case "attribute":
		return r.matchAttributes(attributes)
	case "combined":
		return r.matchCombined(userID, flagKey, environment, attributes, operator)
	default:
		return false
	}
}

func (r *Rule) matchUserID(userID string) bool {
	for _, id := range r.UserIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func (r *Rule) matchPercentage(userID, flagKey string) bool {
	if userID == "" {
		return false
	}
	h := fnv.New32a()
	h.Write([]byte(userID + flagKey))
	hash := h.Sum32()
	percentage := int(hash % 100)
	return percentage < r.Percentage
}

func (r *Rule) matchEnvironment(environment string) bool {
	for _, env := range r.Environments {
		if strings.EqualFold(env, environment) {
			return true
		}
	}
	return false
}

func (r *Rule) matchAttributes(attributes map[string]string) bool {
	for key, expected := range r.Attributes {
		actual, ok := attributes[key]
		if !ok || actual != expected {
			return false
		}
	}
	return true
}

func (r *Rule) matchCombined(userID, flagKey, environment string, attributes map[string]string, operator string) bool {
	hasConditions := false
	anyMatch := false
	allMatch := true

	if len(r.UserIDs) > 0 {
		hasConditions = true
		matched := r.matchUserID(userID)
		anyMatch = anyMatch || matched
		allMatch = allMatch && matched
	}

	if r.Percentage > 0 {
		hasConditions = true
		matched := r.matchPercentage(userID, flagKey)
		anyMatch = anyMatch || matched
		allMatch = allMatch && matched
	}

	if len(r.Environments) > 0 {
		hasConditions = true
		matched := r.matchEnvironment(environment)
		anyMatch = anyMatch || matched
		allMatch = allMatch && matched
	}

	if len(r.Attributes) > 0 {
		hasConditions = true
		matched := r.matchAttributes(attributes)
		anyMatch = anyMatch || matched
		allMatch = allMatch && matched
	}

	if !hasConditions {
		return true
	}

	if operator == "AND" {
		return allMatch
	}
	return anyMatch
}

func GetFlag(key string) *FeatureFlag {
	configMutex.RLock()
	defer configMutex.RUnlock()
	for _, f := range currentConfig.Flags {
		if f.Key == key {
			return &f
		}
	}
	return nil
}

func GetAllFlags() []FeatureFlag {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return currentConfig.Flags
}

func EvaluateAllFlags(userID, environment string, attributes map[string]string) map[string]bool {
	configMutex.RLock()
	defer configMutex.RUnlock()
	results := make(map[string]bool)
	for _, flag := range currentConfig.Flags {
		results[flag.Key] = flag.Evaluate(userID, environment, attributes)
	}
	return results
}

func ParseIntOrDefault(s string, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func ParseBoolOrDefault(s string, def bool) bool {
	v, err := strconv.ParseBool(s)
	if err != nil {
		return def
	}
	return v
}

func GetFlagStats() map[string]FlagStats {
	statsMutex.RLock()
	defer statsMutex.RUnlock()
	result := make(map[string]FlagStats)
	for k, v := range flagStats {
		result[k] = v
	}
	return result
}

func RecordEvaluation(flagKey string, result bool) {
	statsMutex.Lock()
	defer statsMutex.Unlock()
	stats := flagStats[flagKey]
	stats.TotalCount++
	if result {
		stats.TrueCount++
	} else {
		stats.FalseCount++
	}
	flagStats[flagKey] = stats
}

type FlagStats struct {
	TotalCount  int     `json:"totalCount"`
	TrueCount   int     `json:"trueCount"`
	FalseCount  int     `json:"falseCount"`
	TrueRatio   float64 `json:"trueRatio"`
}

func CalculateStats() map[string]FlagStats {
	statsMutex.RLock()
	defer statsMutex.RUnlock()
	result := make(map[string]FlagStats)
	for k, v := range flagStats {
		v.TrueRatio = 0
		if v.TotalCount > 0 {
			v.TrueRatio = float64(v.TrueCount) / float64(v.TotalCount)
		}
		result[k] = v
	}
	return result
}
