package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"kbunny/pkg/config"
	"kbunny/pkg/scaffold"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

var (
	diffDeployment string
)

// Helmfile structure for parsing
type Helmfile struct {
	Repositories []struct {
		Name string `yaml:"name"`
		URL  string `yaml:"url"`
	} `yaml:"repositories"`
	Releases []struct {
		Name      string   `yaml:"name"`
		Namespace string   `yaml:"namespace"`
		Chart     string   `yaml:"chart"`
		Version   string   `yaml:"version"`
		Values    []string `yaml:"values"`
	} `yaml:"releases"`
}

var diffCmd = &cobra.Command{
	Use:   "diff [deployment]",
	Short: "Diff relevant values.yaml against chart defaults",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Resolve Root
		root := RootDir
		if cmd.Flags().Changed("root") || rootCmd.PersistentFlags().Changed("root") {
			root = RootDir
		} else if viper.IsSet("defaultRoot") {
			if !rootCmd.PersistentFlags().Changed("root") {
				root = viper.GetString("defaultRoot")
			}
		}

		deployment := diffDeployment
		if len(args) > 0 {
			deployment = args[0]
		}

		// Interactive selection if missing
		if deployment == "" {
			deployments, err := listSubDirs(root)
			if err != nil {
				return fmt.Errorf("failed to list deployments in %s: %w", root, err)
			}
			if len(deployments) == 0 {
				return fmt.Errorf("no deployments found in %s", root)
			}
			prompt := &survey.Select{
				Message: "Select Deployment:",
				Options: deployments,
			}
			if err := survey.AskOne(prompt, &deployment); err != nil {
				return err
			}
		}

		if deployment == "" {
			return fmt.Errorf("deployment must be specified")
		}

		// 2. Locate helmfile.yaml
		baseDir := filepath.Join(root, deployment, "base")
		helmfilePath := filepath.Join(baseDir, "helmfile.yaml")

		if _, err := os.Stat(helmfilePath); os.IsNotExist(err) {
			return fmt.Errorf("helmfile.yaml not found at %s. Not a helm deployment?", helmfilePath)
		}

		// 3. Parse helmfile.yaml
		data, err := os.ReadFile(helmfilePath)
		if err != nil {
			return fmt.Errorf("failed to read helmfile: %w", err)
		}

		var hf Helmfile
		if err := yaml.Unmarshal(data, &hf); err != nil {
			return fmt.Errorf("failed to parse helmfile: %w", err)
		}

		if len(hf.Releases) == 0 {
			return fmt.Errorf("no releases found in helmfile")
		}
		// Assume first release
		release := hf.Releases[0]

		opts := scaffold.Options{
			ChartVersion: release.Version,
		}

		// Try to resolve repo/chart
		if idx := strings.Index(release.Chart, "/"); idx != -1 {
			repoPrefix := release.Chart[:idx]
			chartPath := release.Chart[idx+1:]

			foundRepo := false
			for _, r := range hf.Repositories {
				if r.Name == repoPrefix {
					opts.ChartRepoURL = r.URL
					opts.ChartName = chartPath
					opts.IsOCI = false
					foundRepo = true
					break
				}
			}

			if !foundRepo {
				// Assume OCI or full URL
				opts.IsOCI = true
				opts.ChartName = release.Chart
			}
		} else {
			opts.IsOCI = true
			opts.ChartName = release.Chart
		}

		// 5. Fetch defaults
		fmt.Printf("Fetching default values for %s (%s)...\n", opts.ChartName, opts.ChartVersion)
		s := scaffold.New(AppFs)
		defaults, err := s.FetchHelmValues(opts)
		if err != nil {
			return fmt.Errorf("failed to fetch default values: %w", err)
		}

		// 6. Save to temporary file
		kbunnyDir := config.ProjectConfigDir
		if err := os.MkdirAll(kbunnyDir, 0755); err != nil {
			return fmt.Errorf("failed to create .kbunny dir: %w", err)
		}

		// Ensure usage of .gitignore
		if err := ensureGitIgnore(kbunnyDir + "/"); err != nil {
			fmt.Printf("Warning: failed to update .gitignore: %v\n", err)
		}

		defaultsFile := filepath.Join(kbunnyDir, fmt.Sprintf("default-values-%s.yaml", deployment))
		if err := os.WriteFile(defaultsFile, []byte(defaults), 0644); err != nil {
			return fmt.Errorf("failed to write defaults file: %w", err)
		}

		// 7. Find user values file
		userValuesPath := ""
		for _, v := range release.Values {
			p := filepath.Join(baseDir, v)
			if _, err := os.Stat(p); err == nil {
				userValuesPath = p
				break
			}
		}
		if userValuesPath == "" {
			return fmt.Errorf("no existing values file found from helmfile list: %v", release.Values)
		}

		// 8. Run diff
		fmt.Printf("Diffing %s vs %s...\n", defaultsFile, userValuesPath)

		c := exec.Command("git", "diff", "--no-index", defaultsFile, userValuesPath)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				if exitErr.ExitCode() == 1 {
					// Diff found, that's fine
					return nil
				}
			}
			return fmt.Errorf("git diff failed: %w", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)
	diffCmd.Flags().StringVarP(&diffDeployment, "deployment", "d", "", "Deployment name")
}
