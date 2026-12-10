package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

type Deck struct {
	remain map[Card]bool
	cards  []Card
}

func GetDeck() *Deck {
	deck := Deck{}
	deck.remain = make(map[Card]bool)
	deck.cards = make([]Card, 0, 52)
	for _, suit := range SUITS {
		for _, rank := range RANKS {
			card := Card{
				suit: suit,
				rank: rank,
			}
			deck.remain[card] = true
			deck.cards = append(deck.cards, card)
		}
	}

	deck.Shuffle()

	return &deck
}

func (d *Deck) TakeCard() (Card, error) {
	if len(d.cards) == 0 {
		return Card{}, errors.New("Deck is empty")
	}

	randomCardIdx := rand.IntN(len(d.cards))
	randCard := d.cards[randomCardIdx]
	for deckIdx, deckCard := range d.cards {
		if deckCard == randCard {
			d.cards = append(d.cards[:deckIdx], d.cards[deckIdx+1:]...)
		}
	}

	d.remain[randCard] = false
	return randCard, nil
}

func (d *Deck) TakeTwoCards() (Card, Card, error) {
	first, err := d.TakeCard()
	if err != nil {
		return Card{}, Card{}, fmt.Errorf("take card error: %w", err)
	}
	second, err := d.TakeCard()
	if err != nil {
		return Card{}, Card{}, fmt.Errorf("take card error: %w", err)
	}

	return first, second, nil
}

func (d *Deck) Shuffle() {
	shuffledCards := make([]Card, 0, len(d.cards))
	for len(d.cards) > 0 {
		randomCardIdx := rand.IntN(len(d.cards))
		randCard := d.cards[randomCardIdx]
		d.cards = append(d.cards[:randomCardIdx], d.cards[randomCardIdx+1:]...)
		shuffledCards = append(shuffledCards, randCard)
	}
	d.cards = shuffledCards
}

func (d *Deck) RefillDeckAndShuffle() {
	d.cards = make([]Card, 0, 52)

	for _, suit := range SUITS {
		for _, rank := range RANKS {
			card := Card{
				suit: suit,
				rank: rank,
			}
			d.remain[card] = true
			d.cards = append(d.cards, card)
		}
	}

	d.Shuffle()
}
