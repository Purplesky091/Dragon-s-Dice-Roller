package main

import (
	"dice/diceroller"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
)

var cliMode = flag.Bool("cli", false, "run as a local interactive cli instead of a discord bot. Useful for local testing.")
var opts = &slog.HandlerOptions{Level: slog.LevelInfo}
var logger = slog.New(slog.NewTextHandler(os.Stdout, opts))
var diceRenderer *diceroller.DiceRenderer = diceroller.NewDiceRenderer()

var rollOptions = []*discordgo.ApplicationCommandOption{
	{
		Type:        discordgo.ApplicationCommandOptionString,
		Name:        "dice",
		Description: "Dice format (i.e. 2d6, d20, 4d4)",
		Required:    true,
	},
}

var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "roll",
		Description: "Roll dice in <number>d<number> format (ie 2d6)",
		Options:     rollOptions,
	},
	{
		Name:        "dr",
		Description: "alias for dice roll",
		Options:     rollOptions,
	},
}

func respond(session *discordgo.Session, interactionEvent *discordgo.InteractionCreate, content string) {
	err := session.InteractionRespond(interactionEvent.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
		},
	})
	if err != nil {
		slog.Error("Failed to respond to interaction", "error", err)
	}
}

func handleRoll(session *discordgo.Session, interactionEvent *discordgo.InteractionCreate) {
	options := interactionEvent.ApplicationCommandData().Options

	diceStr := options[0].StringValue()
	dice, err := diceroller.NewDice(diceStr)
	if err != nil {
		respond(session, interactionEvent, fmt.Sprintf("Invalid dice: %s", err))
		return
	}
	rollType := "normal"
	if len(options) > 1 {
		rollType = options[1].StringValue()
	}

	var msg string

	switch rollType {
	default:
		roll := dice.Roll()
		msg = diceRenderer.RenderRoll(dice.String(), roll)
	}

	respond(session, interactionEvent, msg)
}

func main() {
	flag.Parse()
	slog.SetDefault(logger)
	if *cliMode {
		cli := new(CLI)
		cli.Run()
		return
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		slog.Error("DISCORD_TOKEN env var not set.")
		os.Exit(1)
	}

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		slog.Error("Error creating Discord session", "error", err)
		os.Exit(1)
	}

	dg.AddHandler(func(session *discordgo.Session, interactionEvent *discordgo.InteractionCreate) {
		if interactionEvent.Type != discordgo.InteractionApplicationCommand {
			return
		}

		switch interactionEvent.ApplicationCommandData().Name {
		case "roll", "dr":
			handleRoll(session, interactionEvent)
		}
	})

	err = dg.Open()
	if err != nil {
		slog.Error("Error opening connection to Discord", "error", err)
		os.Exit(1)
	}
	defer dg.Close()

	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for index, cmd := range commands {
		registered, err := dg.ApplicationCommandCreate(dg.State.User.ID, "", cmd)
		if err != nil {
			slog.Error("Could not register command", "name", cmd.Name)
			os.Exit(1)
		}
		registeredCommands[index] = registered
		slog.Info("Registered slash command", "name", cmd.Name)
	}

	slog.Info("Bot is running. Press ctrl + c to quit")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	slog.Info("Bot shut down cleanly.")
}
