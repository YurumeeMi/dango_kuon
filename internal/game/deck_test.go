package game

import "testing"

func TestGenerateDeck(t *testing.T) {
	tests := []struct {
		name        string
		playerCount int
		handSize    int
		expected    int
	}{
		{"Min Player", 2, 7, 96},
		{"Std Size", 8, 10, 192},
		{"Latge Room", 16, 7, 192},
		{"Max Cap", 16, 20, 384},
		{"Exact deck boundary", 5, 15, 96},
		{"Above deck boundary", 4, 19, 192},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deck, err := generateDeck(tt.playerCount, tt.handSize)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(deck.Cards) != tt.expected {
				t.Errorf("expcted %d cards, got %d",
					tt.expected, len(deck.Cards))
			}
		})
	}
}

func TestGenerateInvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		playerCount int
		handSize    int
	}{
		{"Too few players", 1, 7},
		{"Too many players", 17, 7},
		{"Zero hand size", 4, 0},
		{"Negative hand size", 4, -1},
		{"Excessive hand size", 4, 21},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deck, err := generateDeck(tt.playerCount, tt.handSize)

			if err == nil {
				t.Error("expected an error, got nil")
			}

			if deck != nil {
				t.Error("expected a nil deck")
			}
		})
	}
}

func TestUniqueCardIDs(t *testing.T) {
	deck, err := generateDeck(16, 20)
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]bool)

	for _, card := range deck.Cards {
		if card.ID == "" {
			t.Error("card has an empty ID")
		}

		if seen[card.ID] {
			t.Errorf("duplicate card ID: %s", card.ID)
		}
		seen[card.ID] = true
	}
}
