package game

import (
	"fmt"
	"testing"
)

func TestNewMatch(t *testing.T) {
	players := []string{"p1", "p2", "p3", "p4"}

	match, err := NewMatch(players, 7)
	if err != nil {
		t.Fatal(err)
	}

	if len(match.Hands) != 4 {
		t.Fatal("expcted 4 player hands")
	}

	for _, id := range players {
		hand, exists := match.Hands[id]

		if !exists {
			t.Fatalf("missing hand for %s", id)
		}

		if hand.Size() != 7 {
			t.Errorf("player %s has %d cards, expected 7", id, hand.Size())
		}

		if len(match.DrawPile.Cards) != 67 {
			t.Errorf("expected 67 remaining cards, got %d",
				len(match.DrawPile.Cards))
		}

		if match.Direction != 1 {
			t.Error("expected clockwise direction")
		}
	}
}

func TestMatchOpeningDiscard(t *testing.T) {
	match, err := NewMatch([]string{"p1", "p2"}, 7)
	if err != nil {
		t.Fatal(err)
	}

	if len(match.DiscardPile) != 1 {
		t.Fatal("expected one opening discard")
	}

	card := match.DiscardPile[0]

	if card.Type != Number {
		t.Error("opening discard must be a number card")
	}

	if match.CurrentColor != card.Color {
		t.Error("current color does not match opening discard")
	}
}

func TestMatchStartingPlayer(t *testing.T) {
	players := []string{"p1", "p2", "p3", "p4"}

	match, err := NewMatch(players, 7)
	if err != nil {
		t.Fatal(err)
	}

	if match.CurrentTurn < 0 ||
		match.CurrentTurn >= len(players) {
		t.Fatal("invalid starting player index")
	}

	current := match.CurrentPlayer()

	if current != players[match.CurrentTurn] {
		t.Error("incorrect current player")
	}
}

func TestMatchMaximumCapacity(t *testing.T) {
	players := make([]string, 16)

	for i := range players {
		players[i] = fmt.Sprintf("p%d", i+1)
	}

	match, err := NewMatch(players, 20)
	if err != nil {
		t.Fatal(err)
	}

	if len(match.Hands) != 16 {
		t.Fatal("expected 16 player hands")
	}

	for _, id := range players {
		hand, exists := match.Hands[id]

		if !exists {
			t.Fatalf("missing hand for %s", id)
		}

		if hand.Size() != 20 {
			t.Errorf("player %s has incorrect hand size", id)
		}
	}

	if len(match.DrawPile.Cards) != 63 {
		t.Errorf("expected 63 remaining cards, got %d",
			len(match.DrawPile.Cards))
	}
}

func TestMatchInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		players  []string
		handSize int
	}{
		{"No players", []string{}, 7},
		{"Single player", []string{"p1"}, 7},
		{"Duplicate IDs", []string{"p1", "p1"}, 7},
		{"Empty ID", []string{"p1", ""}, 7},
		{"Invalid hand size", []string{"p1", "p2"}, 0},
		{"Excessive hand size", []string{"p1", "p2"}, 21},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := NewMatch(tt.players, tt.handSize)

			if err == nil {
				t.Error("expected initialization error")
			}

			if match != nil {
				t.Error("expected nil match")
			}
		})
	}
}

func TestMatchCardConservation(t *testing.T) {
	players := []string{"p1", "p2", "p3", "p4"}

	match, err := NewMatch(players, 7)
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]bool)

	checkCard := func(card Card) {
		t.Helper()

		if card.ID == "" {
			t.Fatal("empty card ID")
		}

		if seen[card.ID] {
			t.Fatalf("duplicate card detected: %s", card.ID)
		}

		seen[card.ID] = true
	}

	for _, card := range match.DrawPile.Cards {
		checkCard(card)
	}

	for _, card := range match.DiscardPile {
		checkCard(card)
	}

	for _, hand := range match.Hands {
		for _, card := range hand.Cards() {
			checkCard(card)
		}
	}

	if len(seen) != 96 {
		t.Errorf("expected 96 unique cards, got %d", len(seen))
	}
}
