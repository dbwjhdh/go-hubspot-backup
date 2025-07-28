package main

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Backup struct {
		HAPPTOKEN string `yaml:"private-app-token"`
	} `yaml:"backup"`
}

func loadConfig() (*Config, error) {
	config := &Config{}
	configPath := "./config.yaml"

	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	d := yaml.NewDecoder(file)

	if err := d.Decode(&config); err != nil {
		return nil, err
	}

	return config, nil
}
