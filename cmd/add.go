package cmd

import (
	"bufio"
	"fmt"
	"os"

	"github.com/JulesEfrei/go-crm-cli/internal/app"
	"github.com/JulesEfrei/go-crm-cli/internal/config"
	"github.com/JulesEfrei/go-crm-cli/internal/storage"
	"github.com/spf13/cobra"
)

var (
	newUserName  string
	newUserEmail string
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Create a new user.",
	Long: `Create a new user.
Example:

crm add // Interactive mode

crm add --name=<name> --email=<email> //Passing flags (long)
crm add -n <name> -e <email> //Passing flags (Shorten)

When using flags, both email and name are required.
`,
	Run: func(cmd *cobra.Command, args []string) {
		if (newUserName != "" && newUserEmail == "") || (newUserName == "" && newUserEmail != "") {
			fmt.Println("When using flags, both email and name are required.")
			return
		}

		if newUserName != "" && newUserEmail != "" {
			contact, err := storage.NewContact(newUserName, newUserEmail)
			if err != nil {
				fmt.Println(err)
				return
			}
			if err := config.Config.Store.Add(contact); err != nil {
				fmt.Println(err)
				return
			}
			return
		}

		reader := bufio.NewReader(os.Stdin)
		app.NewContact(reader, config.Config.Store)

		return
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringVarP(&newUserName, "name", "n", "", "Name of the user.")
	addCmd.Flags().StringVarP(&newUserEmail, "email", "e", "", "Email of the user.")
}
