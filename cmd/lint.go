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
lintRoot        string
lintProject     string
lintOverlay     string
lintInteractive bool
lintAll         bool
)

var lintCmd = &cobra.Command{
	Use:   "lint [project] [overlay]",
	Short: "Lint project files using yamllint",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Resolve Root
		root := lintRoot
		if root == "" {
			if viper.IsSet("defaultRoot") {
				root = viper.GetString("defaultRoot")
			} else {
				root = "manifests"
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
			projects, err := listSubDirs(root)
			if err != nil {
				return fmt.Errorf("failed to list projects in %s: %w", root, err)
			}
			for _, p := range projects {
				targets = append(targets, filepath.Join(root, p))
			}
		} else {
			project := lintProject
			overlay := lintOverlay

			if len(args) > 0 {
				project = args[0]
			}
			if len(args) > 1 {
				overlay = args[1]
			}

			// Interactive
			if lintInteractive {
				if project == "" {
					projects, err := listSubDirs(root)
					if err != nil {
						return fmt.Errorf("failed to list projects in %s: %w", root, err)
					}
					if len(projects) == 0 {
						return fmt.Errorf("no projects found")
					}
					prompt := &survey.Select{Message: "Select Project:", Options: projects}
					survey.AskOne(prompt, &project)
				}
				// Optionally ask for overlay, but standard lint targets the whole project
				// Keeping it simple: if overlay is provided, we could refine, but linting project is safer/standard
				if overlay == "" && project != "" {
					// We can skip asking for overlay if linting the whole project is what we do mostly
					// But previous impl asked. 
					overlaysDir := filepath.Join(root, project, "overlays")
					overlays, err := listSubDirs(overlaysDir)
					if err == nil && len(overlays) > 0 {
                         // Check prompt logic... the user said "same behavior in terms of flags/interactive"
                         // If I just select project, I can lint project. 
                         // To match previous exact behavior:
                         prompt := &survey.Select{Message: "Select Overlay:", Options: overlays}
				         survey.AskOne(prompt, &overlay)
                    }
				}
			}

			if project == "" {
				return fmt.Errorf("project must be specified (or use --all)")
			}
			
			targets = append(targets, filepath.Join(root, project))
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
	lintCmd.Flags().StringVar(&lintRoot, "root", "", "Root directory")
	lintCmd.Flags().StringVar(&lintProject, "project", "", "Project name")
	lintCmd.Flags().StringVar(&lintOverlay, "overlay", "", "Overlay name")
	lintCmd.Flags().BoolVarP(&lintInteractive, "interactive", "i", false, "Interactive mode")
	lintCmd.Flags().BoolVar(&lintAll, "all", false, "Lint all projects in root")
}
