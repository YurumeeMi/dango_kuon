package game

import (
	"errors"
	"time"
)

type PlayerState struct {
	ID         string `json:"id"`
	CardCount  int    `json:"card_count"`
	AFKStrikes int    `json:"afk_strikes"`
	IsAFK      bool   `json:"is_afk"`
}

type GameState struct {
	Players          []PlayerState    `json:"players"`
	Hand             []Card           `json:"hand"`
	TopCard          Card             `json:"top_card"`
	CurrentColor     Color            `json:"current_color"`
	CurrentPlayer    string           `json:"current_player"`
	Direction        int              `json:"direction"`
	DrawPileCount    int              `json:"draw_pile_count"`
	PendingDraw      int              `json:"pending_draw"`
	Winner           string           `json:"winner"`
	YourTurn         bool             `json:"your_turn"`
	GameOver         bool             `json:"game_over"`
	AvailableActions AvailableActions `json:"available_actions"`
	TurnDeadline     *time.Time       `json:"turn_deadline"`
}

func (m *Match) GetState(playerID string) (*GameState, error) {

	hand, exists := m.Hands[playerID]
	if !exists {
		return nil, errors.New("player not found in match")
	}

	if m.CurrentTurn < 0 || m.CurrentTurn >= len(m.PlayerOrder) {
		return nil, errors.New("invalid current turn")
	}

	if m.DrawPile == nil {
		return nil, errors.New("draw pile not init")
	}

	topCard, err := m.TopCard()
	if err != nil {
		return nil, err
	}

	players := make([]PlayerState, 0, len(m.PlayerOrder))

	for _, id := range m.PlayerOrder {
		playerHand, exists := m.Hands[id]
		if !exists || playerHand == nil {
			return nil, errors.New("player hand missing")
		}

		players = append(players, PlayerState{
			ID:         id,
			CardCount:  playerHand.Size(),
			AFKStrikes: m.AFKStrikes[id],
			IsAFK:      m.AFKStrikes[id] >= 3,
		})
	}

	gameOver := m.Winner != ""

	state := &GameState{
		Players:          players,
		Hand:             hand.Cards(),
		TopCard:          topCard,
		CurrentColor:     m.CurrentColor,
		CurrentPlayer:    m.CurrentPlayer(),
		Direction:        m.Direction,
		DrawPileCount:    len(m.DrawPile.Cards),
		PendingDraw:      m.PendingDraw,
		Winner:           m.Winner,
		YourTurn:         !gameOver && m.IsPlayerTurn(playerID),
		GameOver:         gameOver,
		AvailableActions: m.GetAvailableActions(playerID), // checks if there are available actions

	}

	if !m.TurnDeadline.IsZero() && !gameOver {
		deadline := m.TurnDeadline
		state.TurnDeadline = &deadline
	}
	return state, nil
}
