package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configPrintCmd = &cobra.Command{
	Use:   "print",
	Short: "Print effective configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		settings := viper.AllSettings()
		data, err := yaml.Marshal(settings)
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		fmt.Println("Sources:")
		file := viper.ConfigFileUsed()
		if file != "" {
			fmt.Printf("- %s\n", file)
		} else {
			fmt.Println("- (Defaults/Env only)")
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configPrintCmd)
}
