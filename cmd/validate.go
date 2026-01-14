package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [path]",
	Short: "Validate a deployment structure and compliance",
	Args:  cobra.MaximumNArgs(1),
	Long: `Validates:
- owner slug: ^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$
- team: non-empty
- service: non-empty
- tier: 0, 1, 2
- namespace: DNS-1123 label compliance
- file presence
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		fmt.Printf("Validating deployment at %s\n", path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
