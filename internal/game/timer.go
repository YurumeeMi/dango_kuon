package game

import "time"

func (m *Match) ResetTurnTimer() {
	if m.TurnDuration <= 0 || m.Winner != "" {
		m.TurnDeadline = time.Time{}
		return
	}

	m.TurnDeadline = time.Now().Add(m.TurnDuration)

}

func (m *Match) TurnExpired() bool {
	if m.TurnDeadline.IsZero() || m.Winner != "" {
		return false
	}

	return !time.Now().Before(m.TurnDeadline)
}

func (m *Match) HandleTimeout() error {
	if m.Winner != "" || !m.TurnExpired() {
		return nil
	}

	playerID := m.CurrentPlayer()

	if m.PendingDraw > 0 {
		if err := m.ResolvePenalty(playerID); err != nil {
			return err
		}
	} else {
		if _, err := m.DrawCard(playerID); err != nil {
			return err
		}
	}

	m.AFKStrikes[playerID]++
	m.ResetTurnTimer()

	return nil
}
