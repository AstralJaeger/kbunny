package cmd

import (
	"fmt"
	"path/filepath"

	"kbunny/pkg/config"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	bsOwner      string
	bsTeam       string
	bsOverlaySet string
	bsRoot       string
	bsYes        bool
	bsLocal      bool
)

var bootstrapCmd = &cobra.Command{
	Use:   "bootstrap",
	Short: "Create a global config file",
	RunE: func(cmd *cobra.Command, args []string) error {
		var path string
		var err error

		if bsLocal {
			// Project local config
			path, err = filepath.Abs(config.ProjectConfigFile)
		} else {
			// Global config
			path, err = config.GetGlobalConfigPath()
		}

		if err != nil {
			return err
		}

		if !bsYes {
			exists, _ := afero.Exists(AppFs, path)
			if exists {
				return fmt.Errorf("config file already exists at %s. Use --yes to overwrite", path)
			}
		}

		// Defaults
		overlaySets := []string{"onprem-1", "onprem-2", "onprem-3", "cloud-1", "cloud-2", "cloud-3"}
		if bsOverlaySet == "none" {
			overlaySets = []string{}
		}

		cfg := config.Config{
			OverlaySets: overlaySets,
			DefaultRoot: bsRoot,
			Labels: []config.LabelDefinition{
				{Name: "owner", Key: "organization.example.com/owner", DefaultValue: bsOwner},
				{Name: "team", Key: "organization.example.com/team", DefaultValue: bsTeam},
				{Name: "service", Key: "runtime.example.com/service"},
				{Name: "tier", Key: "runtime.example.com/tier"},
			},
		}
		if cfg.DefaultRoot == "" {
			cfg.DefaultRoot = "manifests"
		}

		data, err := yaml.Marshal(cfg)
		if err != nil {
			return err
		}

		if err := AppFs.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := afero.WriteFile(AppFs, path, data, 0644); err != nil {
			return err
		}

		fmt.Printf("Config created at %s\n", path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(bootstrapCmd)
	bootstrapCmd.Flags().StringVar(&bsOwner, "owner", "", "Default owner")
	bootstrapCmd.Flags().StringVar(&bsTeam, "team", "", "Default team")
	bootstrapCmd.Flags().StringVar(&bsOverlaySet, "overlay-set", "all", "Default overlay set")
	bootstrapCmd.Flags().StringVar(&bsRoot, "default-root", "", "Default root directory")
	bootstrapCmd.Flags().BoolVar(&bsYes, "yes", false, "Overwrite existing")
	bootstrapCmd.Flags().BoolVar(&bsLocal, "local", false, "Create project local config (.kbunny)")
}
