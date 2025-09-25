package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/JulesEfrei/go-crm-cli/internal/config"
	"github.com/spf13/cobra"
)

var (
	updateId    string
	updateName  string
	updateEmail string
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a user.",
	Long: `Update name and/or email address of a user.
Example:

crm update --id=<id> --name=<name> --email=<email> //Passing flags (long)
crm update -i <id> -n <name> -e <email> //Passing flags (Shorten)`,
	Run: func(cmd *cobra.Command, args []string) {
		idToUpdate, err := strconv.Atoi(strings.TrimSpace(updateId))

		if err != nil {
			fmt.Println("An error has occurred.")
			fmt.Println(err)
		}

		err = config.Config.Store.Update(idToUpdate, strings.TrimSpace(updateName), strings.TrimSpace(updateEmail))
		if err != nil {
			fmt.Println(err)
			return
		}

		return
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

	updateCmd.Flags().StringVarP(&updateId, "id", "i", "", "Id of the user.")
	updateCmd.Flags().StringVarP(&updateName, "name", "n", "", "New name of the user.")
	updateCmd.Flags().StringVarP(&updateEmail, "email", "e", "", "New email of the user.")

	updateCmd.MarkFlagRequired("id")
}
