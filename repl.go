package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"
)

type cliCommand struct {
	name		string
	description	string
	callback	func(*config, []string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand {
		"exit": {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
		"help": {
			name:			"help",
			description:	"Displays a help message",
			callback:		commandHelp,
		},
		"map": {
			name:			"map",
			description:	"Displays the next location areas",
			callback:		commandMap,
		},
		"mapb": {
			name:			"mapb",
			description:	"Displays the previous location areas",
			callback:		commandMapB,
		},
		"explore": {
			name:			"explore",
			description:	"Takes the name of a location area as an argument and lists all Pokemon located there",
			callback: 		commandExplore,
		},
		"catch": {
			name:			"catch",
			description:	"Takes the name of a Pokemon as an argument and adds them to the Pokedex",
			callback:		commandCatch,
		},
		"inspect": {
			name:			"inspect",
			description:	"Takes the name of a pokemon in your Pokedex and prints the name, height, weight, stats, and type(s) of the pokemon",
			callback:		commandInspect,
		},
		"pokedex" : {
			name: 			"pokedex",
			description:	"Prints a list of all the names of the Pokemon the user has caught",
			callback:		commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	res := make([]string, 0)
	newStr := strings.ToLower(text)
	chars := make([]rune, 0)

	for _, let := range newStr {
		if let != ' ' {
			chars = append(chars, let)
		} else if len(chars) > 0 {
			res = append(res, string(chars))
			chars = []rune{}
		}
	}

	if len(chars) > 0 {
		res = append(res, string(chars))
	}

	return res
}

func StartRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		command := words[0]
		argList := words[1:]
		commandList := getCommands()
		if c, ok := commandList[command]; ok {
			err := c.callback(cfg, argList)
			if err != nil {
				fmt.Println("ERROR OCCURED!")
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
