package cmd

import (
	"github.com/JulesEfrei/go-crm-cli/internal/app"
	"github.com/JulesEfrei/go-crm-cli/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List users.",
	Long: `List all users.
Example:

crm list
`,
	Run: func(cmd *cobra.Command, args []string) {
		app.ListContact(config.Config.Store)
		return
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
