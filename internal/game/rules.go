package game

import "errors"

type Rules struct {
	MatchColor      bool
	MatchNumber     bool
	MatchAction     bool
	AllowWild       bool
	StackingEnabled bool
}

func DefaultRules() Rules {
	return Rules{
		MatchColor:      true,
		MatchNumber:     true,
		MatchAction:     true,
		AllowWild:       true,
		StackingEnabled: false,
	}
}

func (m *Match) TopCard() (Card, error) {
	if len(m.DiscardPile) == 0 {
		return Card{}, errors.New("discard pile is empty")
	}

	return m.DiscardPile[len(m.DiscardPile)-1], nil
}

func (m *Match) CanPlayCard(card Card) bool {
	top, err := m.TopCard()
	if err != nil {
		return false
	}

	if card.Type == Wild {
		return m.Rules.AllowWild
	}

	if m.Rules.MatchColor && card.Color == m.CurrentColor {
		return true
	}

	if m.Rules.MatchNumber &&
		card.Type == Number &&
		top.Type == Number &&
		card.Value == top.Value {
		return true
	}

	if m.Rules.MatchAction &&
		card.Type != Number &&
		card.Type == top.Type {
		return true
	}

	return false
}

func (m *Match) ValidatePlay(playerID, cardID string) error {

	if m.Winner != "" {
		return errors.New("match has already ended")
	}
	hand, exists := m.Hands[playerID]
	if !exists {
		return errors.New("player not found in match")
	}

	if !m.IsPlayerTurn(playerID) {
		return errors.New("not your turn")
	}
	card, exists := hand.Get(cardID)
	if !exists {
		return errors.New("card not found in hand")
	}

	if m.PendingDraw > 0 {
		if !m.Rules.StackingEnabled {
			return errors.New("stacking is disabled")
		}

		if card.Type != DrawTwo {
			return errors.New("only draw cards can be stacked")
		}

		return nil
	}

	if !m.CanPlayCard(card) {
		return errors.New("card cannot be played")
	}

	return nil

}
