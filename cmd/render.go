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
	renderDeployment string
	renderOverlay    string
)

var renderCmd = &cobra.Command{
	Use:   "render [deployment] [overlay]",
	Short: "Render a specific overlay using Kustomize",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Resolve Root
		root := RootDir
		if cmd.Flags().Changed("root") || rootCmd.PersistentFlags().Changed("root") {
			root = RootDir
		} else if viper.IsSet("defaultRoot") {
			// If not set by flag, respect config, though RootDir defaults to "manifests" via flag default
			// This logic is tricky. RootDir will have value "manifests" if flag not present.
			// Ideally we want: Flag > Config > Default.
			// RootDir has "manifests". If config says "custom", we should use "custom".
			// How to verify if RootDir is "default" or "user set"? PersistentFlags().Changed("root").
			if !rootCmd.PersistentFlags().Changed("root") {
				root = viper.GetString("defaultRoot")
			}
		}

		deployment := renderDeployment
		overlay := renderOverlay

		// Parse args over flags if provided
		if len(args) > 0 {
			deployment = args[0]
		}
		if len(args) > 1 {
			overlay = args[1]
		}

		// Interactive selection if missing
		// Select Deployment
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

		// Select Overlay
		if overlay == "" {
			overlaysDir := filepath.Join(root, deployment, "overlays")
			overlays, err := listSubDirs(overlaysDir)
			if err != nil {
				return fmt.Errorf("failed to list overlays in %s: %w", overlaysDir, err)
			}
			if len(overlays) == 0 {
				return fmt.Errorf("no overlays found for deployment %s", deployment)
			}

			prompt := &survey.Select{
				Message: "Select Overlay:",
				Options: overlays,
			}
			if err := survey.AskOne(prompt, &overlay); err != nil {
				return err
			}
		}

		if deployment == "" || overlay == "" {
			return fmt.Errorf("deployment and overlay must be specified")
		}

		// 2. Perform Render
		targetPath := filepath.Join(root, deployment, "overlays", overlay)
		outputDir := "rendered"
		outputFile := filepath.Join(outputDir, fmt.Sprintf("%s.%s.rendered.yaml", overlay, deployment))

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

	renderCmd.Flags().StringVarP(&renderDeployment, "deployment", "d", "", "Deployment name")
	renderCmd.Flags().StringVarP(&renderOverlay, "overlay", "o", "", "Overlay name")
}
