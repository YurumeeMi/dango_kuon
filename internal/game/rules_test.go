package game

import "testing"

func newRulesTestMatch() *Match {
	return &Match{
		PlayerOrder:  []string{"p1", "p2"},
		CurrentTurn:  0,
		Direction:    1,
		CurrentColor: Red,
		Rules:        DefaultRules(),
		Hands: map[string]*Hand{
			"p1": NewHand(),
			"p2": NewHand(),
		},
		DiscardPile: []Card{
			{ID: "1", Color: Red, Type: Number, Value: 5},
		},
	}
}

func TestCanPlayCard(t *testing.T) {
	m := newRulesTestMatch()

	tests := []struct {
		name     string
		card     Card
		expected bool
	}{
		{"Same color", Card{Color: Red, Type: Number, Value: 8}, true},
		{"Same number", Card{Color: Blue, Type: Number, Value: 5}, true},
		{"No match", Card{Color: Green, Type: Number, Value: 3}, false},
		{"Matching action color", Card{Color: Red, Type: Skip}, true},
		{"Invalid action", Card{Color: Yellow, Type: Reverse}, false},
		{"Wild card", Card{Color: WildColor, Type: Wild}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := m.CanPlayCard(tt.card)

			if result != tt.expected {
				t.Errorf("expected %t, got %t", tt.expected, result)
			}
		})
	}
}

func TestDisabledColorMatching(t *testing.T) {
	m := newRulesTestMatch()

	m.Rules.MatchColor = false

	card := Card{Color: Red, Type: Number, Value: 8}

	if m.CanPlayCard(card) {
		t.Error("color matching should be disabled")
	}
}

func TestDisabledNumberMatching(t *testing.T) {
	m := newRulesTestMatch()

	m.Rules.MatchNumber = false

	card := Card{Color: Blue, Type: Number, Value: 5}

	if m.CanPlayCard(card) {
		t.Error("number matching should be disabled")
	}
}

func TestDisabledWild(t *testing.T) {
	m := newRulesTestMatch()

	m.Rules.AllowWild = false

	card := Card{Color: WildColor, Type: Wild}

	if m.CanPlayCard(card) {
		t.Error("wild cards should be disabled")
	}
}

func TestActionMatching(t *testing.T) {
	m := newRulesTestMatch()

	m.DiscardPile = []Card{
		{ID: "1", Color: Red, Type: Skip},
	}

	card := Card{Color: Blue, Type: Skip}

	if !m.CanPlayCard(card) {
		t.Error("matching action should be allowed")
	}

	m.Rules.MatchAction = false

	if m.CanPlayCard(card) {
		t.Error("action matching should be disabled")
	}
}

func TestValidatePlay(t *testing.T) {
	m := newRulesTestMatch()

	err := m.Hands["p1"].Add(
		Card{ID: "2", Color: Red, Type: Number, Value: 8},
		Card{ID: "3", Color: Blue, Type: Number, Value: 9},
	)

	if err != nil {
		t.Fatal(err)
	}

	err = m.Hands["p2"].Add(
		Card{ID: "4", Color: Red, Type: Number, Value: 3},
	)

	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		playerID string
		cardID   string
		wantErr  bool
	}{
		{"Valid play", "p1", "2", false},
		{"Illegal card", "p1", "3", true},
		{"Missing card", "p1", "999", true},
		{"Wrong turn", "p2", "4", true},
		{"Unknown player", "p3", "2", true},
		{"Opponent card", "p1", "4", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := m.ValidatePlay(tt.playerID, tt.cardID)

			if (err != nil) != tt.wantErr {
				t.Errorf("unexpected validation result: %v", err)
			}
		})
	}
}

func TestEmptyDiscardPile(t *testing.T) {
	m := newRulesTestMatch()

	m.DiscardPile = nil

	_, err := m.TopCard()
	if err == nil {
		t.Error("expected empty discard pile error")
	}

	card := Card{Color: Red, Type: Number, Value: 5}

	if m.CanPlayCard(card) {
		t.Error("cannot play against empty discard pile")
	}
}

func TestWildActiveColor(t *testing.T) {
	m := newRulesTestMatch()

	m.DiscardPile = []Card{
		{ID: "1", Color: WildColor, Type: Wild},
	}

	m.CurrentColor = Blue

	blue := Card{Color: Blue, Type: Number, Value: 7}
	red := Card{Color: Red, Type: Number, Value: 7}

	if !m.CanPlayCard(blue) {
		t.Error("active color should be accepted")
	}

	if m.CanPlayCard(red) {
		t.Error("inactive color should be rejected")
	}
}
