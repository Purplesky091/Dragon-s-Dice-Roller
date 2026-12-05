package main

import (
	"bufio"
	"dice/diceroller"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type CLI struct{}

const EXIT_SHORT = "e"
const EXIT = "exit"

func (console *CLI) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	var diceRenderer *diceroller.DiceRenderer = diceroller.NewDiceRenderer(5)
	var input string

	for {
		fmt.Println("Type e or exit to quit.")
		fmt.Print("Enter dice you wish to roll (format: <num>d<num>): ")
		if scanner.Scan() {
			input = scanner.Text()
		}
		slog.Debug("User input", "input", input)
		if strings.ToLower(input) == EXIT_SHORT || strings.ToLower(input) == EXIT {
			fmt.Println("Exiting dice program")
			os.Exit(0)
		}
		dice, err := diceroller.NewDice(input)

		if err != nil {
			fmt.Println("Error", err)
			continue
		}

		diceRoll := dice.Roll()
		result := diceRenderer.RenderRoll(dice.String(), diceRoll)
		fmt.Println(result)
	}

}
