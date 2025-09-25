package main

import (
	"github.com/JulesEfrei/go-crm-cli/cmd"
	"github.com/JulesEfrei/go-crm-cli/internal/config"
)

func main() {
	config.InitConfig()

	cmd.Execute()
}
