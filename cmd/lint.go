package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	lintDeployment string
	lintOverlay    string
	lintAll        bool
)

var lintCmd = &cobra.Command{
	Use:   "lint [deployment] [overlay]",
	Short: "Lint deployment files using yamllint",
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

		// 2. Find yamllint config at git root
		gitRoot, err := getGitRoot()
		if err != nil {
			return fmt.Errorf("failed to find git root: %w", err)
		}

		// Check for .yamllint, .yamllint.yaml, .yamllint.yml
		configPath := ""
		candidates := []string{".yamllint", ".yamllint.yaml", ".yamllint.yml"}
		for _, c := range candidates {
			p := filepath.Join(gitRoot, c)
			if _, err := os.Stat(p); err == nil {
				configPath = p
				break
			}
		}

		if configPath == "" {
			return fmt.Errorf("no yamllint config found in git root: %s", gitRoot)
		}

		// Collect targets
		var targets []string

		if lintAll {
			deployments, err := listSubDirs(root)
			if err != nil {
				return fmt.Errorf("failed to list deployments in %s: %w", root, err)
			}
			for _, p := range deployments {
				targets = append(targets, filepath.Join(root, p))
			}
		} else {
			deployment := lintDeployment
			// overlay := lintOverlay // Unused

			if len(args) > 0 {
				deployment = args[0]
			}
			// if len(args) > 1 {
			// 	overlay = args[1]
			// }

			// Interactive if deployment missing
			if deployment == "" {
				deployments, err := listSubDirs(root)
				if err != nil {
					return fmt.Errorf("failed to list deployments in %s: %w", root, err)
				}
				if len(deployments) == 0 {
					return fmt.Errorf("no deployments found")
				}
				prompt := &survey.Select{Message: "Select Deployment:", Options: deployments}
				survey.AskOne(prompt, &deployment)
			}

			if deployment == "" {
				return fmt.Errorf("deployment must be specified (or use --all)")
			}

			targets = append(targets, filepath.Join(root, deployment))
		}

		if len(targets) == 0 {
			return fmt.Errorf("no targets to lint")
		}

		// 3. Run yamllint
		failed := false
		for _, targetDir := range targets {
			fmt.Printf("Linting %s...\n", targetDir)

			lCmd := exec.Command("yamllint", "-c", configPath, targetDir)
			lCmd.Stdout = os.Stdout
			lCmd.Stderr = os.Stderr

			if err := lCmd.Run(); err != nil {
				fmt.Printf("FAIL: %s\n", targetDir)
				failed = true
			}
		}

		if failed {
			return fmt.Errorf("lint checks failed")
		}

		fmt.Println("All lint checks passed!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(lintCmd)
	lintCmd.Flags().StringVarP(&lintDeployment, "deployment", "d", "", "Deployment name")
	lintCmd.Flags().StringVarP(&lintOverlay, "overlay", "o", "", "Overlay name")
	lintCmd.Flags().BoolVarP(&lintAll, "all", "a", false, "Lint all deployments in root")
}
