package main

import (
	"bufio"
	"dice/diceroller"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
)

type CLI struct{}

const EXIT_SHORT = "e"
const EXIT = "exit"

// handles users pressing ctrl + c (just makes output nicer)
func watchForInterrupt() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go func() {
		<-stop
		fmt.Println("\nExiting dice program")
		os.Exit(0)
	}()
}

func (console *CLI) Run() {
	watchForInterrupt() // handle ctrl c

	// dice-rolling loop
	scanner := bufio.NewScanner(os.Stdin)
	var diceRenderer *diceroller.DiceRenderer = diceroller.NewDiceRenderer()
	var input string

	for {
		fmt.Println("Enter dice to roll (e.g. 2d6, d20, 4d4kh2). Type e or exit to quit.")
		fmt.Print("> ")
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
