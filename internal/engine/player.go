package engine

import "math"

type Player struct {
	ID         int64
	stack      Chips
	state      PlayerState
	cards      [2]Card
	currentBet Chips
	alreadyBet bool
}

func GetPlayer(id int64, stack Chips) *Player {
	return &Player{
		ID:         id,
		stack:      stack,
		state:      InGame,
		cards:      [2]Card{},
		alreadyBet: false,
	}
}

func (pl *Player) GiveCards(first, second Card) {
	pl.cards[0] = first
	pl.cards[1] = second
}

func (pl *Player) BetBlind(amount Chips) Chips {
	pl.stack = (Chips)(math.Max(0, (float64)(pl.stack-amount)))
	betAmount := Chips(math.Min(float64(amount), float64(pl.stack)))
	pl.currentBet += betAmount
	return betAmount
}

func (pl *Player) Bet(amount Chips) Chips {
	pl.stack = (Chips)(math.Max(0, (float64)(pl.stack-amount)))
	betAmount := Chips(math.Min(float64(amount), float64(pl.stack)))
	pl.currentBet += betAmount
	pl.alreadyBet = true
	return betAmount
}

func (pl *Player) SetState(ps PlayerState) {
	pl.state = ps
}

func (pl *Player) Stack() Chips {
	return pl.stack
}
