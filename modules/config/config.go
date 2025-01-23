package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	URLs      []string `yaml:"urls"`
	Execution struct {
		ParallelCount int    `yaml:"parallel_count"`
		RepeatCount   int    `yaml:"repeat_count"`
		Order         string `yaml:"order"`
		Wait          struct {
			BetweenURLs                  int `yaml:"between_urls"`
			BetweenURLsFluctuation       int `yaml:"between_urls_fluctuation"`
			BetweenIterations            int `yaml:"between_iterations"`
			BetweenIterationsFluctuation int `yaml:"between_iterations_fluctuation"`
		} `yaml:"wait"`
	} `yaml:"execution"`
	Cache struct {
		Enabled        bool `yaml:"enabled"`
		ClearInterval  int  `yaml:"clear_interval"`
		CleanupOnExit  bool `yaml:"cleanup_on_exit"`
		CleanupOnStart bool `yaml:"cleanup_on_start"`
	} `yaml:"cache"`
	Cookies struct {
		Enabled        bool `yaml:"enabled"`
		ClearInterval  int  `yaml:"clear_interval"`
		CleanupOnExit  bool `yaml:"cleanup_on_exit"`
		CleanupOnStart bool `yaml:"cleanup_on_start"`
	} `yaml:"cookies"`
	Logging struct {
		EnableTrace bool `yaml:"enable_trace"`
	} `yaml:"logging"`
}

func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %v", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("error parsing config file: %v", err)
	}

	return &config, nil
}

func GetExecutableDir() (string, error) {
	execPath, err := os.Executable()
	if err != nil {
		return "", err
	}
	realPath, err := filepath.EvalSymlinks(execPath)
	if err != nil {
		return "", err
	}
	return filepath.Dir(realPath), nil
}
