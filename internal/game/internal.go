package game

type AvailableActions struct {
	PlayableCards     []string `json:"playable_cards"`
	CanDraw           bool     `json:"can_draw"`
	CanResolvePenalty bool     `json:"can_resolve_penalty"`
	WildColors        []Color  `json:"wild_colors"`
}

func (m *Match) GetAvailableActions(playerID string) AvailableActions {
	actions := AvailableActions{
		PlayableCards: make([]string, 0),
		WildColors:    make([]Color, 0),
	}

	if m.Winner != "" {
		return actions
	}

	hand, exists := m.Hands[playerID]
	if !exists || !m.IsPlayerTurn(playerID) {
		return actions
	}

	available := len(m.DrawPile.Cards)

	if len(m.DiscardPile) > 1 {
		available += len(m.DiscardPile) - 1
	}

	actions.CanDraw = m.PendingDraw == 0 && available > 0

	actions.CanResolvePenalty = m.PendingDraw > 0 &&
		available >= m.PendingDraw

	for _, card := range hand.Cards() {
		if err := m.ValidatePlay(playerID, card.ID); err != nil {
			continue
		}

		actions.PlayableCards = append(actions.PlayableCards, card.ID)

		if card.Type == Wild {
			actions.WildColors = []Color{
				Red, Blue, Green, Yellow,
			}
		}
	}
	return actions
}
