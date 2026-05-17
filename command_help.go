package main

import (
	"fmt"
)

func commandHelp(cfg *config, argList []string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	commandList := getCommands()
	for commandName, command := range commandList {
		fmt.Printf("%s: %s\n", commandName, command.description)
	}
	fmt.Println()
	return nil
}
