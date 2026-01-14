/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"kbunny/pkg"
	"kbunny/pkg/config"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	RootDir string
	AppFs   = afero.NewOsFs()
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "kbunny",
	Short: "Scaffold GitOps-friendly Kustomize/Helm/Helmfile deployments",
	Long: `A CLI that scaffolds GitOps-friendly Kustomize/Helm/Helmfile 
deployments to speed up boilerplate creation.

Enforces config precedence: CLI flags > local dotfile > global config > interactive prompt.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(pkg.Banner)
		cmd.Help()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(config.InitConfig)
	rootCmd.PersistentFlags().StringVarP(&RootDir, "root", "r", "manifests", "Root directory")
}
