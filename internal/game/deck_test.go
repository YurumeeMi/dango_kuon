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

func TestShuffle(t *testing.T) {
	deck, err := generateDeck(8, 7)
	if err != nil {
		t.Fatal(err)
	}

	originalSize := len(deck.Cards)
	original := make(map[string]Card)

	for _, card := range deck.Cards {
		original[card.ID] = card
	}

	if err := deck.Shuffle(); err != nil {
		t.Fatal(err)
	}

	if len(deck.Cards) != originalSize {
		t.Fatal("deck size changed after shuffle")
	}

	for _, card := range deck.Cards {
		expected, exists := original[card.ID]

		if !exists {
			t.Fatalf("unknown or duplicate card: %s", card.ID)
		}

		if card != expected {
			t.Errorf("card modified during shuffle: %s", card.ID)
		}
		delete(original, card.ID)
	}

	if len(original) != 0 {
		t.Error("cards missing after shuffle")
	}
}

func TestShuffleEmptyDeck(t *testing.T) {
	deck := NewDeck()

	if err := deck.Shuffle(); err != nil {
		t.Fatal(err)
	}

	if len(deck.Cards) != 0 {
		t.Error("empty deck should remain empty")
	}
}

func TestShuffleSingleCard(t *testing.T) {
	deck := NewDeck()
	deck.addCard(Red, Number, 5)

	original := deck.Cards[0]

	if err := deck.Shuffle(); err != nil {
		t.Fatal(err)
	}

	if len(deck.Cards) != 1 || deck.Cards[0] != original {
		t.Error("Single Card Should Remain Unchanged")
	}
}

func TestDraw(t *testing.T) {
	deck := NewDeck()

	deck.addCard(Red, Number, 5)
	deck.addCard(Blue, Number, 3)

	card, err := deck.Draw()
	if err != nil {
		t.Fatal(err)
	}

	if card.Color != Blue || card.Value != 3 {
		t.Error("incorrect card drawn")
	}

	if len(deck.Cards) != 1 {
		t.Error("incorrect remaining deck size")
	}
}

func TestDrawEmptyDeck(t *testing.T) {

	deck := NewDeck()

	_, err := deck.Draw()
	if err == nil {
		t.Error("expected an error when drawing from empty deck")
	}
}

func TestDrawN(t *testing.T) {
	deck := NewDeck()
	deck.generateBaseDeck()

	cards, err := deck.DrawN(7)
	if err != nil {
		t.Fatal(err)
	}

	if len(cards) != 7 {
		t.Error("expected 7 drawn cards")
	}

	if len(deck.Cards) != 89 {
		t.Error("expected 89 remaining cards")
	}
}

func TestDrawNInvalidCount(t *testing.T) {
	deck := NewDeck()
	deck.generateBaseDeck()

	for _, count := range []int{-1, 0, 97} {
		_, err := deck.DrawN(count)

		if err == nil {
			t.Errorf("expected error for count %d", count)
		}

		if len(deck.Cards) != 96 {
			t.Error("deck changed after invalid draw")
		}
	}
}
