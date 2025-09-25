package app

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/JulesEfrei/go-crm-cli/internal/storage"
)

func ListContact(store storage.Storer) {
	contacts, err := store.GetAll()
	if err != nil {
		fmt.Println(err)
		return
	}
	if len(contacts) == 0 {
		fmt.Println("No contacts.")
		fmt.Println("")
		return
	}

	for _, contact := range contacts {
		contact.Display()
	}
}

func NewContact(reader *bufio.Reader, store storage.Storer) {
	fmt.Println("Add Contact.")

	fmt.Printf("Name: ")
	name, _ := reader.ReadString('\n')

	fmt.Printf("Email: ")
	email, _ := reader.ReadString('\n')

	contact, err := storage.NewContact(strings.TrimSpace(name), strings.TrimSpace(email))
	if err != nil {
		fmt.Println(err)
		return
	}

	err = store.Add(contact)
	if err != nil {
		fmt.Println(err)
		return
	}
}
