package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Segment struct {
	ID    byte  `yaml:"id"`
	Ports []int `yaml:"ports"`
	TPS   int   `yaml:"tps"`
}

type Config struct {
	Segments map[string]Segment `yaml:"segments"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
