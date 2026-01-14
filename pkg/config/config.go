package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	GlobalConfigName = "config.yaml"
	GlobalConfigDir  = "kbunny"
	ProjectConfigDir = ".kbunny"
)

var ProjectConfigFile = filepath.Join(ProjectConfigDir, GlobalConfigName)

type LabelDefinition struct {
	Name         string `mapstructure:"name" yaml:"name"`
	Key          string `mapstructure:"key" yaml:"key"`
	DefaultValue string `mapstructure:"defaultValue" yaml:"defaultValue"`
}

type Config struct {
	OverlaySets []string          `mapstructure:"overlaySets" yaml:"overlaySets"`
	DefaultRoot string            `mapstructure:"defaultRoot" yaml:"defaultRoot"`
	Labels      []LabelDefinition `mapstructure:"labels" yaml:"labels"`
}

// InitConfig reads in config file and ENV variables if set.
func InitConfig() {
	// 1. Set defaults
	viper.SetDefault("defaultRoot", "manifests")
	// Standard defaults as per requirements
	viper.SetDefault("overlaySets", []string{"onprem", "cloud"}) // Simplified defaults, user can override
	viper.SetDefault("type", "kustomize")

	// Set default label keys
	defaultLabels := []LabelDefinition{
		{Name: "owner", Key: "organization.example.com/owner"},
		{Name: "team", Key: "organization.example.com/team"},
		{Name: "service", Key: "runtime.example.com/service"},
		{Name: "tier", Key: "runtime.example.com/tier"},
	}
	viper.SetDefault("labels", defaultLabels)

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
		viper.SetConfigType("yaml")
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
