package cmd

import (
	"kbunny/pkg/scaffold"

	"github.com/spf13/cobra"
)

var overlaysAddCmd = &cobra.Command{
	Use:   "add [overlay1] [overlay2]...",
	Short: "Add overlays to an existing sub-project",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := scaffold.Options{
			Root:      ".",
			Name:      ".", // Target is current dir
			Overlays:  args,
			Namespace: "default",
		}

		s := scaffold.New(AppFs)
		return s.Scaffold(opts)
	},
}

func init() {
	var overlaysCmd = &cobra.Command{
		Use:   "overlays",
		Short: "Manage overlays",
	}
	rootCmd.AddCommand(overlaysCmd)
	overlaysCmd.AddCommand(overlaysAddCmd)
}
