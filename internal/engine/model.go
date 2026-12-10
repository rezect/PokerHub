package engine

type Round int8
type Chips int
type PlayerState int8

const (
	Waiting Round = iota
	Preflop
	Postflop
	Tern
	River
	Showdown
	Finished
)

const (
	WaitingForHand PlayerState = iota
	Folded
	AllIn
	InGame
)

var (
	RANKS = []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	SUITS = []string{"♠", "♥", "♦", "♣"}
)
