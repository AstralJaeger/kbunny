package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	GlobalConfigName  = "config.yaml"
	GlobalConfigDir   = "kbunny"
	ProjectConfigFile = ".kbunny.yaml"
)

type LabelConfig struct {
	Owner   string `mapstructure:"owner" yaml:"owner"`
	Team    string `mapstructure:"team" yaml:"team"`
	Service string `mapstructure:"service" yaml:"service"`
	Tier    string `mapstructure:"tier" yaml:"tier"`
}

type Config struct {
	Owner       string      `mapstructure:"owner" yaml:"owner"`
	Team        string      `mapstructure:"team" yaml:"team"`
	OverlaySets []string    `mapstructure:"overlaySets" yaml:"overlaySets"`
	DefaultRoot string      `mapstructure:"defaultRoot" yaml:"defaultRoot"`
	Labels      LabelConfig `mapstructure:"labels" yaml:"labels"`
}

// InitConfig reads in config file and ENV variables if set.
func InitConfig() {
	// 1. Set defaults
	viper.SetDefault("defaultRoot", "manifests")
	// Standard defaults as per requirements
	viper.SetDefault("overlaySets", []string{"onprem", "cloud"}) // Simplified defaults, user can override
	viper.SetDefault("type", "kustomize")

	// Set default label keys
	viper.SetDefault("labels.owner", "organization.example.com/owner")
	viper.SetDefault("labels.team", "organization.example.com/team")
	viper.SetDefault("labels.service", "runtime.example.com/service")
	viper.SetDefault("labels.tier", "runtime.example.com/tier")

	// 2. Setup Env
	viper.SetEnvPrefix("KHELPER")
	viper.AutomaticEnv()

	// 3. Find global config
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		cfgDir = filepath.Join(home, ".config")
	}
	globalPath := filepath.Join(cfgDir, GlobalConfigDir)

	// Add global path
	viper.AddConfigPath(globalPath)
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	// Read global
	_ = viper.ReadInConfig()

	// 4. Merge project config if exists
	// We check current directory
	projectConfig := filepath.Join(".", ProjectConfigFile)
	if _, err := os.Stat(projectConfig); err == nil {
		viper.SetConfigFile(projectConfig)
		_ = viper.MergeInConfig()
	}
}

// GetGlobalConfigPath returns the path where the global config should be.
func GetGlobalConfigPath() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cfgDir = filepath.Join(home, ".config")
	}
	return filepath.Join(cfgDir, GlobalConfigDir, GlobalConfigName), nil
}
