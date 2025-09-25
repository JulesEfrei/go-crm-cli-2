# CRM CLI

A simple command-line interface (CLI) for managing contacts.

## Description

This is a contact management application that runs in the terminal. It allows you to add, list, update, and remove contacts. The contacts are stored in memory while the application is running.

## Features

- Add new contacts with a name and email.
- List all saved contacts.
- Update existing contacts.
- Remove contacts.
- Two modes of operation: interactive and command-line flags.

## How it works

There are two ways to use this CLI: interactively or via command-line arguments for quick actions.

### Interactive Mode

To start the application in interactive mode, run the following command:

```bash
go run main.go
```

You will be presented with a menu of options:

```
===== Mini CMR =====

[1] - List contact
[2] - Add contact
[3] - Update contact
[4] - Remove contact
[5] - Quit
```

- **List contact**: Displays all the contacts with their ID, name, and email.
- **Add contact**: Prompts you to enter a name and email for a new contact.
- **Update contact**: Asks for the ID of the contact to update and then prompts for the new name and email. You can leave a field blank to keep its current value.
- **Remove contact**: Asks for the ID of the contact to remove.
- **Quit**: Exits the application.

### Command-Line Flags

You can also add a new contact directly from the command line using flags.

#### Add a new user

To add a new user, use the `--new-user`, `--name`, and `--email` flags.

```bash
go run main.go --new-user --name="John" --email="john@doe.com"
```

If the command is successful, it will print the updated contact list and exit.

If you use the `--new-user` flag, you must provide both `--name` and `--email`, otherwise, a usage message will be displayed.

```bash
go run main.go --new-user
Usage: --new-user -name=<name> -email=<email>
```
