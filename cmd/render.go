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
	renderRoot        string
	renderProject     string
	renderOverlay     string
	renderInteractive bool
)

var renderCmd = &cobra.Command{
	Use:   "render [project] [overlay]",
	Short: "Render a specific overlay using Kustomize",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Resolve Root
		root := renderRoot
		if root == "" {
			if viper.IsSet("defaultRoot") {
				root = viper.GetString("defaultRoot")
			} else {
				root = "manifests"
			}
		}

		project := renderProject
		overlay := renderOverlay

		// Parse args over flags if provided
		if len(args) > 0 {
			project = args[0]
		}
		if len(args) > 1 {
			overlay = args[1]
		}

		// Interactive selection
		if renderInteractive {
			// Ask Root? (optional, usually default is fine, user said specify root first (configured?), but let's stick to config/flag)

			// Select Project
			if project == "" {
				projects, err := listSubDirs(root)
				if err != nil {
					return fmt.Errorf("failed to list projects in %s: %w", root, err)
				}
				if len(projects) == 0 {
					return fmt.Errorf("no projects found in %s", root)
				}

				prompt := &survey.Select{
					Message: "Select Project:",
					Options: projects,
				}
				if err := survey.AskOne(prompt, &project); err != nil {
					return err
				}
			}

			// Select Overlay
			if overlay == "" {
				overlaysDir := filepath.Join(root, project, "overlays")
				overlays, err := listSubDirs(overlaysDir)
				if err != nil {
					return fmt.Errorf("failed to list overlays in %s: %w", overlaysDir, err)
				}
				if len(overlays) == 0 {
					return fmt.Errorf("no overlays found for project %s", project)
				}

				prompt := &survey.Select{
					Message: "Select Overlay:",
					Options: overlays,
				}
				if err := survey.AskOne(prompt, &overlay); err != nil {
					return err
				}
			}
		}

		if project == "" || overlay == "" {
			return fmt.Errorf("project and overlay must be specified")
		}

		// 2. Perform Render
		targetPath := filepath.Join(root, project, "overlays", overlay)
		outputDir := "rendered"
		outputFile := filepath.Join(outputDir, fmt.Sprintf("%s.%s.rendered.yaml", overlay, project))

		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			return fmt.Errorf("target overlay path does not exist: %s", targetPath)
		}

		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}

		// Ensure rendered/ is in .gitignore
		if err := ensureGitIgnore("rendered/"); err != nil {
			fmt.Printf("Warning: failed to update .gitignore: %v\n", err)
		}

		fmt.Printf("Rendering %s -> %s\n", targetPath, outputFile)

		kCmd := exec.Command("kustomize", "build", targetPath)
		output, err := kCmd.Output() // Capture stdout
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				return fmt.Errorf("kustomize build failed: %s", string(exitErr.Stderr))
			}
			return fmt.Errorf("kustomize build failed: %w", err)
		}

		if err := os.WriteFile(outputFile, output, 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}

		fmt.Println("Success!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(renderCmd)

	renderCmd.Flags().StringVar(&renderRoot, "root", "", "Root directory for projects")
	renderCmd.Flags().StringVar(&renderProject, "project", "", "Project name")
	renderCmd.Flags().StringVar(&renderOverlay, "overlay", "", "Overlay name")
	renderCmd.Flags().BoolVarP(&renderInteractive, "interactive", "i", false, "Interactive mode")
}
