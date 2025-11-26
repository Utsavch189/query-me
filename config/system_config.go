package config

import (
	"os"

	"github.com/Utsavch189/QueryMe/internal/models"
	"gopkg.in/yaml.v3"
)

func LoadConfig(path string) (*models.SystemConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg models.SystemConfig
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
