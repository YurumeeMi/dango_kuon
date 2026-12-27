package game

func (m *Match) applyCardEffect(card Card) {
	switch card.Type {
	case Skip:
		m.SkipTurn()

	case Reverse:
		m.ReverseDirection()

		if len(m.PlayerOrder) == 2 {
			m.SkipTurn()
		} else {
			m.NextTurn()
		}

	case DrawTwo:
		m.PendingDraw += 2
		m.NextTurn()

	default:
		m.NextTurn()
	}

}
