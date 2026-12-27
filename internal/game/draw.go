package game

import "errors"

func (m *Match) recycleDiscardPile() error {
	if len(m.DiscardPile) <= 1 {
		return errors.New("no cards available to recycle")
	}

	last := len(m.DiscardPile) - 1
	topCard := m.DiscardPile[last]

	recycled := NewDeck()

	recycled.Cards = append(
		recycled.Cards,
		m.DiscardPile[:last]...,
	)

	if err := recycled.Shuffle(); err != nil {
		return err
	}

	m.DrawPile.Cards = append(
		recycled.Cards,
		m.DrawPile.Cards...,
	)

	m.DiscardPile = []Card{topCard}

	return nil
}
func (m *Match) drawCards(count int) ([]Card, error) {
	if count <= 0 {
		return nil, errors.New("invalid draw count")
	}

	if len(m.DrawPile.Cards) < count {
		available := len(m.DrawPile.Cards)

		if len(m.DiscardPile) > 1 {
			available += len(m.DiscardPile) - 1
		}

		if available < count {
			return nil, errors.New("not enough available cards")
		}

		if err := m.recycleDiscardPile(); err != nil {
			return nil, err
		}

	}
	return m.DrawPile.DrawN(count)
}

func (m *Match) DrawCard(playerID string) (Card, error) {
	if m.Winner != "" {
		return Card{}, errors.New("match has already ended")
	}

	hand, exists := m.Hands[playerID]
	if !exists {
		return Card{}, errors.New("player not found")
	}

	if !m.IsPlayerTurn(playerID) {
		return Card{}, errors.New("not your turn")
	}

	if m.PendingDraw > 0 {
		return Card{}, errors.New("resolve pending penalty first")
	}

	cards, err := m.drawCards(1)
	if err != nil {
		return Card{}, err
	}

	card := cards[0]

	if err := hand.Add(card); err != nil {
		m.DrawPile.Cards = append(m.DrawPile.Cards, card)
		return Card{}, err
	}

	m.NextTurn()

	return card, nil
}
