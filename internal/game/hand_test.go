package game

import "testing"

func TestNewHand(t *testing.T) {
	hand := NewHand()

	if hand.Size() != 0 {
		t.Error("new hand should have zero cards")
	}

	if !hand.IsEmpty() {
		t.Error("new hand should be empty")
	}
}

func TestHandAdd(t *testing.T) {
	hand := NewHand()

	card := Card{
		ID:    "1",
		Color: Red,
		Type:  Number,
		Value: 5,
	}

	if err := hand.Add(card); err != nil {
		t.Fatal(err)
	}

	if hand.Size() != 1 {
		t.Error("expected one card")
	}

	if !hand.HasCard("1") {
		t.Error("card missing from hand")
	}
}

func TestHandAddMultipl(t *testing.T) {
	hand := NewHand()

	cards := []Card{
		{ID: "1", Color: Red, Type: Number, Value: 5},
		{ID: "2", Color: Blue, Type: Skip},
		{ID: "3", Color: Green, Type: Reverse},
	}

	if err := hand.Add(cards...); err != nil {
		t.Fatal(err)
	}

	if hand.Size() != 3 {
		t.Errorf("expected 3 cards, got %d", hand.Size())
	}
}

func TestHandDuplicate(t *testing.T) {
	hand := NewHand()

	card := Card{ID: "1", Color: Red, Type: Number, Value: 5}

	if err := hand.Add(card); err != nil {
		t.Fatal(err)
	}

	if err := hand.Add(card); err == nil {
		t.Error("expected duplicate card error")
	}

	if hand.Size() != 1 {
		t.Error("duplicate card was added")
	}
}

func TestHandDuplicateBatch(t *testing.T) {
	hand := NewHand()

	card := Card{ID: "1", Color: Blue, Type: Skip}

	if err := hand.Add(card, card); err == nil {
		t.Error("expected duplicate batch error")
	}

	if !hand.IsEmpty() {
		t.Error("invalid batch modified the hand")
	}
}

func TestHandInvalidCard(t *testing.T) {
	hand := NewHand()

	if err := hand.Add(Card{}); err == nil {
		t.Error("expected invalid card ID error")
	}

	if !hand.IsEmpty() {
		t.Error("invalid card was added")
	}
}

func TestHandRemove(t *testing.T) {
	hand := NewHand()

	cards := []Card{
		{ID: "1", Color: Red, Type: Number, Value: 5},
		{ID: "2", Color: Blue, Type: Skip},
		{ID: "3", Color: Green, Type: Reverse},
	}

	if err := hand.Add(cards...); err != nil {
		t.Fatal(err)
	}

	removed, err := hand.Remove("2")
	if err != nil {
		t.Fatal(err)
	}

	if removed != cards[1] {
		t.Error("incorrect card removed")
	}

	if hand.HasCard("2") {
		t.Error("removed card still exists")
	}

	if hand.Size() != 2 {
		t.Fatal("expected two remaining cards")
	}
	remaining := hand.Cards()

	if remaining[0] != cards[0] || remaining[1] != cards[2] {
		t.Error("remaining card order changed")
	}
}

func TestHandRemoveMissingCard(t *testing.T) {
	hand := NewHand()

	_, err := hand.Remove("999")

	if err == nil {
		t.Error("expected card not found error")
	}
}

func TestHandCardsCopy(t *testing.T) {
	hand := NewHand()

	card := Card{ID: "1", Color: Red, Type: Number, Value: 5}

	if err := hand.Add(card); err != nil {
		t.Fatal(err)
	}

	cards := hand.Cards()
	cards[0].Color = Blue

	if hand.Cards()[0].Color != Red {
		t.Error("external modification affected internal hand")
	}
}
