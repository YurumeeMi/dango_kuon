package game

import (
	"errors"
	"strconv"
)

type Deck struct {
	Cards []Card
}

func NewDeck() *Deck {
	return &Deck{
		Cards: make([]Card, 0),
	}
}

func (d *Deck) addCard(color Color, cardType CardType, value int) {
	card := Card{
		ID:    strconv.Itoa(len(d.Cards) + 1),
		Color: color,
		Type:  cardType,
		Value: value,
	}

	d.Cards = append(d.Cards, card)
}

func (d *Deck) generateBaseDeck() {
	colors := []Color{Red, Blue, Green, Yellow}

	for _, color := range colors {
		for value := 0; value <= 9; value++ {
			d.addCard(color, Number, value)
			d.addCard(color, Number, value)
		}

		d.addCard(color, Skip, 0)
		d.addCard(color, Reverse, 0)
		d.addCard(color, DrawTwo, 0)
	}

	for i := 0; i < 4; i++ {
		d.addCard(WildColor, Wild, 0)
	}
}

func generateDeck(playerCount, handSize int) (*Deck, error) {
	requiredCards := (playerCount * handSize) + 21

	if playerCount < 2 || playerCount > 16 {
		return nil, errors.New("invalid player count")
	}

	if handSize < 1 || handSize > 20 {
		return nil, errors.New("invalid hand size")
	}

	deck := NewDeck()

	for len(deck.Cards) < requiredCards {
		deck.generateBaseDeck()
	}

	return deck, nil
}
