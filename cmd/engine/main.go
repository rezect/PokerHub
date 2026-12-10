package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
)

type Card struct {
	Suit string
	Rank string
}

func (c Card) String() string {
	return fmt.Sprintf("%s%s", c.Suit, c.Rank)
}

type Deck struct {
	remain map[Card]bool
	cards  []Card
}

var (
	RANKS = []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	SUITS = []string{"♠", "♥", "♦", "♣"}
)

func GetDeck() *Deck {
	deck := Deck{}
	deck.remain = make(map[Card]bool)
	deck.cards = make([]Card, 0, 52)
	for _, suit := range SUITS {
		for _, rank := range RANKS {
			card := Card{
				Suit: suit,
				Rank: rank,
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

func RefillDeckAndShuffle(d *Deck) {
	d.cards = make([]Card, 0, 52)

	for _, suit := range SUITS {
		for _, rank := range RANKS {
			card := Card{
				Suit: suit,
				Rank: rank,
			}
			d.remain[card] = true
			d.cards = append(d.cards, card)
		}
	}

	d.Shuffle()
}

func main() {
	deck := GetDeck()
	deck.Shuffle()
	for true {
		var comand string = ""
		fmt.Scan(&comand)
		switch comand {
		case "go":
			first, second, err := deck.TakeTwoCards()
			if err != nil {
				os.Exit(1)
			}
			fmt.Printf("%s %s\n", first, second)
		}
	}
}
