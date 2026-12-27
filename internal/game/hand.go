package game

import "errors"

type Hand struct {
	cards []Card
}

func NewHand() *Hand {
	return &Hand{
		cards: make([]Card, 0),
	}
}

func (h *Hand) HasCard(id string) bool {
	for _, card := range h.cards {
		if card.ID == id {
			return true
		}
	}

	return false
}

func (h *Hand) Add(cards ...Card) error {
	seen := make(map[string]bool)

	for _, card := range cards {
		if card.ID == "" {
			return errors.New("invalid card ID")
		}

		if h.HasCard(card.ID) || seen[card.ID] {
			return errors.New("duplicate card")
		}
		seen[card.ID] = true
	}

	h.cards = append(h.cards, cards...)

	return nil
}

func (h *Hand) Remove(id string) (Card, error) {
	for i, card := range h.cards {
		if card.ID == id {
			copy(h.cards[i:], h.cards[i+1:])

			last := len(h.cards) - 1
			h.cards[last] = Card{}
			h.cards = h.cards[:last]

			return card, nil
		}
	}

	return Card{}, errors.New("card not found in hand")
}

func (h *Hand) Size() int {
	return len(h.cards)
}

func (h *Hand) IsEmpty() bool {
	return len(h.cards) == 0
}

func (h *Hand) Cards() []Card {
	cards := make([]Card, len(h.cards))
	copy(cards, h.cards)

	return cards
}

func (h *Hand) Get(id string) (Card, bool) {
	for _, card := range h.cards {
		if card.ID == id {
			return card, true
		}
	}

	return Card{}, false
}
