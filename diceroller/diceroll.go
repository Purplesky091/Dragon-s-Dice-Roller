package diceroller

import (
	"fmt"
)

type DiceRoll struct {
	result  int
	rolls   []int
	dropped []int
}

func (diceRoll DiceRoll) String() string {
	return fmt.Sprintf("rolls:%v\nsum:%d", diceRoll.rolls, diceRoll.result)
}
