package engine

import "fmt"

type Hand struct {
	players     []*Player
	deck        *Deck
	cards       []Card
	round       Round
	sb          Chips
	bb          Chips
	pot         Chips
	currentBet  Chips
	beginnerIdx int
}

func GetNewHand(sb, bb Chips, players ...*Player) *Hand {
	if len(players) < 2 {
		return nil
	}
	deck := GetDeck()

	hand := Hand{
		players:    players,
		deck:       deck,
		cards:      make([]Card, 0, 5),
		round:      Waiting,
		sb:         sb,
		bb:         bb,
		currentBet: bb,
	}

	return &hand
}

func (h *Hand) nextRound() {
	switch h.round {
	case Waiting:
		h.round = Preflop
		return
	case Preflop:
		h.round = Postflop
		return
	case Postflop:
		h.round = Tern
		return
	case Tern:
		h.round = River
		return
	case River:
		h.round = Showdown
		return
	case Showdown:
		h.round = Finished
		return
	case Finished:
		h.round = Finished
		return
	}
}

func (h *Hand) StartHandCLI() error {
	fmt.Printf("Раздача началась!")
	h.playersReset()
	err := h.giveCards()
	if err != nil {
		return fmt.Errorf("give cards error: %w", err)
	}

	var currentPlayerIdx int = 0
	playerBet := h.players[0].BetBlind(h.sb)
	h.pot += playerBet
	if h.players[0].Stack() <= 0 {
		h.players[0].state = AllIn
	}
	playerBet = h.players[1].BetBlind(h.bb)
	h.pot += playerBet
	if h.players[1].Stack() <= 0 {
		h.players[1].state = AllIn
	}
	h.currentBet = h.bb

	if len(h.players) == 2 {
		currentPlayerIdx = 0
	} else if len(h.players) > 2 {
		currentPlayerIdx = 2
	} else {
		panic("minimum 2 player needed")
	}
	h.beginnerIdx = currentPlayerIdx

	isNewRound := true
	var command string
	for h.round != Finished {
		if h.round == Showdown {
			fmt.Printf("Карты игроков за столом:\n")
			for _, player := range h.players {
				if player.state == AllIn || player.state == InGame {
					fmt.Printf("#%d: [%s %s]\n", player.ID, player.cards[0], player.cards[1])
				}
			}

			fmt.Println()
			fmt.Printf(
				"Карты на столе: [%s %s %s %s %s]\n",
				h.cards[0],
				h.cards[1],
				h.cards[2],
				h.cards[3],
				h.cards[4],
			)

			h.nextRound()
			isNewRound = true
			continue
		}

		if isNewRound {
			if h.round == Postflop {
				newCard, _ := h.deck.TakeCard()
				h.cards = append(h.cards, newCard)
				newCard, _ = h.deck.TakeCard()
				h.cards = append(h.cards, newCard)
				newCard, _ = h.deck.TakeCard()
				h.cards = append(h.cards, newCard)
			} else if h.round == Tern || h.round == River {
				newCard, _ := h.deck.TakeCard()
				h.cards = append(h.cards, newCard)
			}
			currentPlayerIdx = h.beginnerIdx
			isNewRound = false
		}
		currentPlayer := h.players[currentPlayerIdx]

		if currentPlayer.currentBet == h.currentBet && currentPlayer.alreadyBet {
			h.nextRound()
			isNewRound = true
			continue
		}
		if currentPlayer.state == Folded {
			if currentPlayerIdx == len(h.players)-1 {
				currentPlayerIdx = 0
			} else {
				currentPlayerIdx++
			}
			continue
		}

		fmt.Printf(
			"\nХодит игрок #%d:\n[%s %s]\nКарты на столе: %v\nCтек: %d фишек\nТекущая ставка: %d\nТвоя ставка в этом раунде: %d\n(fold/call/raise 100)>>> ",
			currentPlayerIdx+1,
			currentPlayer.cards[0],
			currentPlayer.cards[1],
			h.cards,
			currentPlayer.stack,
			h.currentBet,
			currentPlayer.currentBet,
		)

		fmt.Scan(&command)
		switch command {
		case "call":
			currentPlayer.Bet(h.currentBet - currentPlayer.currentBet)
		case "fold":
			currentPlayer.state = Folded
		case "raise":
			var amount Chips
			_, err := fmt.Scan(&amount)
			if err != nil {
				fmt.Printf("raise must be positive integer: %s\nTry again\n", err)
				continue
			}
			currentPlayer.Bet(amount)
			h.currentBet = amount
		default:
			fmt.Printf("enter one of: 'call' / 'raise 100' / 'fold'")
		}

		if currentPlayerIdx == len(h.players)-1 {
			currentPlayerIdx = 0
		} else {
			currentPlayerIdx++
		}
	}

	return nil
}

func (h *Hand) playersReset() {
	for i := range h.players {
		h.players[i].state = InGame
		h.players[i].currentBet = 0
		h.players[i].alreadyBet = false
	}
}

func (h *Hand) giveCards() error {
	for _, player := range h.players {
		first, second, err := h.deck.TakeTwoCards()
		if err != nil {
			return err
		}
		player.GiveCards(first, second)
	}

	return nil
}
