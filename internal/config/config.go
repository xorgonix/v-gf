package config

import (
	"encoding/json"
	"os"
	"sync"
)

type LLMConfig struct {
	BaseURL    string `json:"llm_base_url"`
	Model      string `json:"llm_model"`
	JudgeModel string `json:"llm_judge_model"`
	APIKey     string `json:"llm_api_key"`
}

var (
	once     sync.Once
	instance *LLMConfig
	loadErr  error
)

func Load() (*LLMConfig, error) {
	once.Do(func() {
		data, err := os.ReadFile("config.json")
		if err != nil {
			loadErr = err
			return
		}

		var cfg LLMConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			loadErr = err
			return
		}

		if cfg.JudgeModel == "" {
			cfg.JudgeModel = cfg.Model
		}
		instance = &cfg
	})

	return instance, loadErr
}
