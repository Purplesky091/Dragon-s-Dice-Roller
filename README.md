# Dice Roller

A Discord bot (with a local CLI fallback) for rolling dice using standard
tabletop notation, e.g. `2d6`, `d20`, `4d4kh2`.

## Features

- Roll dice in `<count>d<faces>` format (count defaults to 1 if omitted, e.g. `d20`)
- Keep/drop modifiers: `khN` (keep highest N), `klN` (keep lowest N),
  `dhN` (drop highest N), `dlN` (drop lowest N)
- Results rendered in a table showing individual rolls and the total
- Discord slash commands: `/roll` and `/dr` (alias)

## Usage

### Discord bot

Set your bot token as an environment variable and run the binary:

```sh
export DISCORD_TOKEN=your-bot-token-here
go run .
```

Then use the slash commands in any channel the bot has joined:

```
/roll dice:2d6
/dr dice:4d4kh2
```

### Local CLI mode

Pass the `-cli` flag to run locally without Discord (no token needed):

```sh
go run . -cli
```

You'll be prompted to enter dice notation directly in the terminal. This is
handy for testing changes without connecting to Discord.

### Command-line flags

| Flag   | Default | Description                                              |
|--------|---------|----------------------------------------------------------|
| `-cli` | `false` | Run as a local interactive CLI instead of the Discord bot |

Run `go run . -h` to see all available flags.

## Dice notation

```
<count>d<faces>[<keep/drop><n>]
```

| Example  | Meaning                          |
|----------|-----------------------------------|
| `d20`    | Roll one 20-sided die             |
| `2d6`    | Roll two 6-sided dice             |
| `4d6kh3` | Roll four d6, keep the highest 3  |
| `4d6dl1` | Roll four d6, drop the lowest 1   |

## Limits

To protect the host machine (and anyone running the bot) from abusive or
accidental input, dice input is bounded:

| Limit                        | Value |
|-------------------------------|-------|
| Max input length              | 16 characters |
| Max number of dice            | 1000  |
| Max number of faces per die   | 1000  |
| Max dice to keep/drop         | can't exceed the number of dice rolled |

Requests exceeding these limits are rejected with an error message instead
of being processed.

## Project structure

- `main.go` / `cli.go` — Discord bot wiring and CLI entry point
- `diceroller/` — dice parsing, rolling, keep/drop logic, and table rendering

## Requirements

- Go 1.26+
- A Discord bot token (for bot mode) — see the [Discord Developer Portal](https://discord.com/developers/applications)

## Building

```sh
go build .
```
