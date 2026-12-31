package game

import (
	"crypto/rand"
	"errors"
	"math/big"
	"time"
)

type Match struct {
	PlayerOrder  []string
	Hands        map[string]*Hand
	DrawPile     *Deck
	DiscardPile  []Card
	CurrentTurn  int
	Direction    int
	CurrentColor Color
	Rules        Rules
	PendingDraw  int
	Winner       string
	TurnDuration time.Duration
	TurnDeadline time.Time
	AFKStrikes   map[string]int
}

func (m *Match) dealCards(handSize int) error {
	for i := 0; i < handSize; i++ {
		for _, playerID := range m.PlayerOrder {
			card, err := m.DrawPile.Draw()
			if err != nil {
				return err
			}

			if err := m.Hands[playerID].Add(card); err != nil {
				return err
			}
		}
	}

	return nil
}

func (m *Match) initializeDiscardPile() error {
	cards := m.DrawPile.Cards

	for i := len(cards) - 1; i >= 0; i-- {
		if cards[i].Type == Number {
			last := len(cards) - 1

			cards[i], cards[last] = cards[last], cards[i]

			card, err := m.DrawPile.Draw()

			if err != nil {

				return err
			}

			m.DiscardPile = append(m.DiscardPile, card)
			m.CurrentColor = card.Color

			return m.DrawPile.Shuffle()
		}
	}

	return errors.New("no number card available")
}

func (m *Match) selectStartingPlayer() error {
	if len(m.PlayerOrder) == 0 {
		return errors.New("no players in match")
	}

	n, err := rand.Int(
		rand.Reader,
		big.NewInt(int64(len(m.PlayerOrder))),
	)

	if err != nil {
		return err
	}

	m.CurrentTurn = int(n.Int64())

	return nil
}

func NewMatch(playerIDs []string, handSize int) (*Match, error) {
	deck, err := generateDeck(len(playerIDs), handSize)
	if err != nil {
		return nil, err
	}

	hands := make(map[string]*Hand)

	for _, id := range playerIDs {
		if id == "" {
			return nil, errors.New("invalid player ID")
		}

		if _, exists := hands[id]; exists {
			return nil, errors.New("duplicate player ID")
		}

		hands[id] = NewHand()
	}

	if err := deck.Shuffle(); err != nil {
		return nil, err
	}

	match := &Match{
		PlayerOrder: append([]string(nil), playerIDs...),
		Hands:       hands,
		DrawPile:    deck,
		DiscardPile: make([]Card, 0),
		Direction:   1,
		Rules:       DefaultRules(),
		AFKStrikes:  make(map[string]int),
	}

	if err := match.initializeDiscardPile(); err != nil {
		return nil, err

	}

	if err := match.dealCards(handSize); err != nil {
		return nil, err
	}

	if err := match.selectStartingPlayer(); err != nil {
		return nil, err
	}

	return match, nil
}

func (m *Match) CurrentPlayer() string {
	return m.PlayerOrder[m.CurrentTurn]
}
