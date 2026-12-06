package diceroller

import (
	"strings"
	"testing"
)

func TestNewDiceRenderer_RowRollSize(t *testing.T) {
	if got := NewDiceRenderer().RowRollSize; got != 5 {
		t.Errorf("default RowRollSize = %d, want 5", got)
	}
	if got := NewDiceRenderer(3).RowRollSize; got != 3 {
		t.Errorf("RowRollSize = %d, want 3", got)
	}
}

func TestCreateRollsSubtable_WrapsRows(t *testing.T) {
	tests := []struct {
		name     string
		rowSize  int
		rolls    []int
		wantRows int
	}{
		{"fewer than one row", 5, []int{1, 2, 3}, 1},
		{"exactly one row", 5, []int{1, 2, 3, 4, 5}, 1},
		{"one past a row", 5, []int{1, 2, 3, 4, 5, 6}, 2},
		{"custom row size", 2, []int{1, 2, 3, 4, 5}, 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := NewDiceRenderer(tc.rowSize).createRollsSubtable(tc.rolls)

			rows := nonEmptyLines(out)
			if len(rows) != tc.wantRows {
				t.Fatalf("got %d rows, want %d:\n%s", len(rows), tc.wantRows, out)
			}
			for i, row := range rows {
				if fields := len(strings.Fields(row)); fields > tc.rowSize {
					t.Errorf("row %d has %d values, want at most %d: %q", i, fields, tc.rowSize, row)
				}
			}
		})
	}
}

func TestRenderRoll(t *testing.T) {
	manyRolls := make([]int, MaxDisplayableRolls+1)
	for i := range manyRolls {
		manyRolls[i] = 1
	}

	tests := []struct {
		name        string
		diceStr     string
		roll        DiceRoll
		wantContain []string
		wantAbsent  []string
	}{
		{
			name:        "plain roll",
			diceStr:     "3d6",
			roll:        DiceRoll{result: 12, rolls: []int{3, 4, 5}},
			wantContain: []string{"3d6", "rolls", "sum", "12"},
			wantAbsent:  []string{"dropped"},
		},
		{
			name:        "roll with dropped dice",
			diceStr:     "4d6dl1",
			roll:        DiceRoll{result: 15, rolls: []int{6, 5, 4}, dropped: []int{1}},
			wantContain: []string{"4d6dl1", "rolls", "dropped", "sum", "15"},
		},
		{
			name:        "too many rolls shows only the sum",
			diceStr:     "31d1",
			roll:        DiceRoll{result: len(manyRolls), rolls: manyRolls},
			wantContain: []string{"31d1", "sum", "31"},
			wantAbsent:  []string{"rolls", "dropped"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := NewDiceRenderer().RenderRoll(tc.diceStr, tc.roll)

			if !strings.HasPrefix(out, "```\n") || !strings.HasSuffix(out, "```") {
				t.Errorf("output is not wrapped in a code block:\n%s", out)
			}
			for _, want := range tc.wantContain {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q:\n%s", want, out)
				}
			}
			for _, absent := range tc.wantAbsent {
				if strings.Contains(out, absent) {
					t.Errorf("output should not contain %q:\n%s", absent, out)
				}
			}
			if len(out) > MaxDiscordMsgLength {
				t.Errorf("output is %d chars, over Discord's limit of %d", len(out), MaxDiscordMsgLength)
			}
		})
	}
}

func TestRenderRoll_ReuseRendererResetsOutput(t *testing.T) {
	renderer := NewDiceRenderer()

	renderer.RenderRoll("4d6dl1", DiceRoll{result: 15, rolls: []int{6, 5, 4}, dropped: []int{1}})
	out := renderer.RenderRoll("1d20", DiceRoll{result: 17, rolls: []int{17}})

	if strings.Contains(out, "4d6dl1") || strings.Contains(out, "dropped") {
		t.Errorf("second render contains output from the first:\n%s", out)
	}
	if strings.Count(out, "```") != 2 {
		t.Errorf("want exactly one code block, got:\n%s", out)
	}
}

func TestRenderRoll_MaxDiceFitsInDiscordMessage(t *testing.T) {
	// The largest dice the parser allows, at the most rolls that are still displayed.
	dice := mustNewDice(t, "30d1000")
	out := NewDiceRenderer().RenderRoll(dice.String(), dice.Roll())

	if len(out) > MaxDiscordMsgLength {
		t.Errorf("output is %d chars, over Discord's limit of %d:\n%s", len(out), MaxDiscordMsgLength, out)
	}
}

func nonEmptyLines(s string) []string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
