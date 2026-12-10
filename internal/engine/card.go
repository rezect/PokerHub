package engine

import "fmt"

type Card struct {
	suit string
	rank string
}

func (c Card) String() string {
	return fmt.Sprintf("%s%s", c.suit, c.rank)
}
