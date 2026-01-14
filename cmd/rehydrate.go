package cmd

import (
	"fmt"
	"path/filepath"

	"kbunny/pkg/scaffold"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	rehydrateDeployment string
)

var rehydrateCmd = &cobra.Command{
	Use:   "rehydrate [deployment]",
	Short: "Re-render manifests for a helm deployment",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Resolve Root
		root := RootDir
		if cmd.Flags().Changed("root") || rootCmd.PersistentFlags().Changed("root") {
			root = RootDir
		} else if viper.IsSet("defaultRoot") {
			if !rootCmd.PersistentFlags().Changed("root") {
				root = viper.GetString("defaultRoot")
			}
		}

		deployment := rehydrateDeployment

		if len(args) > 0 {
			deployment = args[0]
		}

		if deployment == "" {
			deployments, err := listSubDirs(root)
			if err != nil {
				return fmt.Errorf("failed to list deployments: %w", err)
			}
			prompt := &survey.Select{
				Message: "Select Deployment:",
				Options: deployments,
			}
			if err := survey.AskOne(prompt, &deployment); err != nil {
				return err
			}
		}

		deploymentPath := filepath.Join(root, deployment)
		s := scaffold.New(AppFs)
		if err := s.Rehydrate(deploymentPath); err != nil {
			return err
		}

		fmt.Println("Success!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rehydrateCmd)
	rehydrateCmd.Flags().StringVarP(&rehydrateDeployment, "deployment", "d", "", "Deployment name")
}
