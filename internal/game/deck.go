package game

import (
	"crypto/rand"
	"errors"
	"math/big"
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

func (d *Deck) Shuffle() error {
	for i := len(d.Cards) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}

		j := int(n.Int64())

		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	}

	return nil
}

func generateDeck(playerCount, handSize int) (*Deck, error) {
	if playerCount < 2 || playerCount > 16 {
		return nil, errors.New("invalid player count")
	}

	if handSize < 1 || handSize > 20 {
		return nil, errors.New("invalid hand size")
	}

	const reserveCards = 20
	const openingDiscard = 1

	requiredCards := (playerCount * handSize) +
		reserveCards + openingDiscard

	deck := NewDeck()

	for len(deck.Cards) < requiredCards {
		deck.generateBaseDeck()
	}

	return deck, nil
}

func (d *Deck) Draw() (Card, error) {
	if len(d.Cards) == 0 {
		return Card{}, errors.New("deck is empty")
	}

	last := len(d.Cards) - 1

	card := d.Cards[last]
	d.Cards[last] = Card{}
	d.Cards = d.Cards[:last]

	return card, nil
}

func (d *Deck) DrawN(count int) ([]Card, error) {
	if count <= 0 {
		return nil, errors.New("invalid draw  count")
	}

	if count > len(d.Cards) {
		return nil, errors.New("not enough cards")
	}

	drawn := make([]Card, 0, count)

	for i := 0; i < count; i++ {
		card, err := d.Draw()
		if err != nil {
			return nil, err
		}

		drawn = append(drawn, card)
	}

	return drawn, nil

}
