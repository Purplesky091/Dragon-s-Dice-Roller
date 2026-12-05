package main

import (
	"bufio"
	"dice/diceroller"
	"fmt"
	"log/slog"
	"os"
)

type CLI struct{}

func (console *CLI) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	var diceRenderer *diceroller.DiceRenderer = diceroller.NewDiceRenderer(5)
	var input string
	fmt.Print("Enter dice you wish to roll (format: <num>d<num>): ")
	if scanner.Scan() {
		input = scanner.Text()
	}
	slog.Debug("User input", "input", input)
	dice, err := diceroller.NewDice(input)

	if err != nil {
		fmt.Println("Error", err)
		os.Exit(1)
	}

	diceRoll := dice.Roll()
	result := diceRenderer.RenderRoll(dice.String(), diceRoll)
	fmt.Println(result)
}
