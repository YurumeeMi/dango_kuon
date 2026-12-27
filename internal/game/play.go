package game

import "errors"

func IsValidColor(color Color) bool {
	switch color {
	case Red, Blue, Green, Yellow:
		return true
	default:
		return false
	}
}

func (m *Match) PlayCard(
	playerID string,
	cardID string,
	chosenColor Color,
) error {
	if m.Winner != "" {
		return errors.New("match has already ended")
	}

	if m.PendingDraw > 0 {
		return errors.New("draw penalty must be resolved")
	}

	if err := m.ValidatePlay(playerID, cardID); err != nil {
		return err
	}

	hand := m.Hands[playerID]

	card, exists := hand.Get(cardID)

	if !exists {
		return errors.New("card not found")
	}

	if card.Type == Wild && !IsValidColor(chosenColor) {
		return errors.New("invalid wild card color")
	}

	if card.Type != Wild && chosenColor != "" {
		return errors.New("color selection requires a wild card")
	}

	played, err := hand.Remove(cardID)
	if err != nil {
		return err
	}

	m.DiscardPile = append(m.DiscardPile, played)
	if played.Type == Wild {
		m.CurrentColor = chosenColor
	} else {
		m.CurrentColor = played.Color
	}

	if hand.IsEmpty() {
		m.Winner = playerID
		return nil
	}

	m.applyCardEffect(played)

	return nil
}

func (m *Match) ResolvePenalty(playerID string) error {
	if m.Winner != "" {
		return errors.New("match has already ended")
	}

	if !m.IsPlayerTurn(playerID) {
		return errors.New("not your turn")
	}

	if m.PendingDraw <= 0 {
		return errors.New("no pending penalty")
	}

	hand, exists := m.Hands[playerID]
	if !exists {
		return errors.New("player hand not found")
	}

	cards, err := m.DrawPile.DrawN(m.PendingDraw)
	if err != nil {
		return err
	}

	if err := hand.Add(cards...); err != nil {
		for i := len(cards) - 1; i >= 0; i-- {
			m.DrawPile.Cards = append(m.DrawPile.Cards, cards[i])
		}

		return err
	}

	m.PendingDraw = 0
	m.NextTurn()

	return nil
}
