package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"rahulkookal.com/rule-engine/internal/engine"
	"rahulkookal.com/rule-engine/internal/rules"
)

type RuleConfig struct {
	Type        string   `json:"type"`
	Threshold   float64  `json:"threshold,omitempty"`
	AllowedIPs  []string `json:"allowed_ips,omitempty"`
	MaxVelocity int      `json:"max_velocity,omitempty"`
	Score       int      `json:"score,omitempty"`
}

type RulesFile struct {
	Rules []RuleConfig `json:"rules"`
}

// LoadRulesFromDir loads all *.json files from a directory
func LoadRulesFromDir(dir string) ([]engine.Rule, error) {
	var ruleList []engine.Rule

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}

		rules, err := loadRulesFromFile(path)
		if err != nil {
			return fmt.Errorf("error in %s: %w", path, err)
		}

		ruleList = append(ruleList, rules...)
		return nil
	})

	if err != nil {
		return nil, err
	}

	if len(ruleList) == 0 {
		return nil, fmt.Errorf("no rules found in directory: %s", dir)
	}

	return ruleList, nil
}

func loadRulesFromFile(path string) ([]engine.Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config RulesFile
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	var rulesList []engine.Rule
	for _, cfg := range config.Rules {
		rule, err := buildRule(cfg)
		if err != nil {
			return nil, err
		}
		rulesList = append(rulesList, rule)
	}

	return rulesList, nil
}

func buildRule(cfg RuleConfig) (engine.Rule, error) {
	switch cfg.Type {

	case "AMOUNT":
		return rules.AmountRule{
			Threshold: cfg.Threshold,
		}, nil

	case "IP_WHITELIST":
		return rules.NewIPWhitelistRule(cfg.AllowedIPs), nil

	case "VELOCITY":
		return rules.VelocityRule{
			MaxAllowed: cfg.MaxVelocity,
			Score:      cfg.Score,
		}, nil

	default:
		return nil, fmt.Errorf("unknown rule type: %s", cfg.Type)
	}
}
