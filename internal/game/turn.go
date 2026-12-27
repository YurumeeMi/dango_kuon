package game

func (m *Match) NextTurn() {
	playerCount := len(m.PlayerOrder)

	m.CurrentTurn = (m.CurrentTurn + m.Direction + playerCount) % playerCount
}

func (m *Match) ReverseDirection() {
	m.Direction *= -1
}

func (m *Match) SkipTurn() {
	m.NextTurn()
	m.NextTurn()
}

func (m *Match) IsPlayerTurn(playerID string) bool {
	return m.CurrentPlayer() == playerID
}
