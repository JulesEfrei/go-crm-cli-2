package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/JulesEfrei/go-crm-cli/internal/config"
	"github.com/spf13/cobra"
)

var (
	removeId string
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a user.",
	Long: `Remove a user.
Example:
crm remove --id=<id> //Passing flags (long)
crm remove -i <id> //Passing flags (Shorten)

Id flag is required.`,
	Run: func(cmd *cobra.Command, args []string) {
		if removeId == "" {
			fmt.Println("Id is required.")
			return
		}

		idToRemove, err := strconv.Atoi(strings.TrimSpace(removeId))

		if err != nil {
			fmt.Println("An error has occurred.")
			fmt.Println(err)
		}

		err = config.Config.Store.Delete(idToRemove)
		if err != nil {
			fmt.Println(err)
			return
		}

		return
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().StringVarP(&removeId, "id", "i", "", "Id of the user to remove.")

	removeCmd.MarkFlagRequired("id")
}
