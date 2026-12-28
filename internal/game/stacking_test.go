package game

import (
	"testing"
)

func TestStackingDisabled(t *testing.T) {
	m := newPlayTestMatch(t)

	m.Rules.StackingEnabled = false
	m.PendingDraw = 2

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: Red, Type: DrawTwo},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = m.PlayCard("p1", "101", "")
	if err == nil {
		t.Fatal("stacking was allowed while disabled")
	}

	if m.PendingDraw != 2 {
		t.Error("penalty changed unexpectedly")
	}

	if !m.Hands["p1"].HasCard("101") {
		t.Error("card removed after rejected play")
	}
}

func TestStackingChain(t *testing.T) {
	m := newPlayTestMatch(t)

	m.Rules.StackingEnabled = true

	plays := []struct {
		playerID string
		card     Card
		expected int
	}{
		{"p1", Card{ID: "101", Color: Red, Type: DrawTwo}, 2},
		{"p2", Card{ID: "102", Color: Blue, Type: DrawTwo}, 4},
		{"p3", Card{ID: "103", Color: Green, Type: DrawTwo}, 6},
	}
	for _, play := range plays {
		err := m.Hands[play.playerID].Add(play.card)
		if err != nil {
			t.Fatal(err)
		}

		err = m.PlayCard(play.playerID, play.card.ID, "")
		if err != nil {
			t.Fatalf("%s failed to stack: %v", play.playerID, err)
		}

		if m.PendingDraw != play.expected {
			t.Fatalf("expected penalty %d, got %d",
				play.expected, m.PendingDraw)
		}
	}

	if m.CurrentPlayer() != "p4" {
		t.Fatal("expected p4 to receive penalty")
	}

	before := m.Hands["p4"].Size()

	if err := m.ResolvePenalty("p4"); err != nil {
		t.Fatal(err)
	}

	if m.Hands["p4"].Size() != before+6 {
		t.Error("incorrect number of penalty cards")
	}

	if m.PendingDraw != 0 {
		t.Error("penalty was not cleared")
	}

	if m.CurrentPlayer() != "p1" {
		t.Error("turn did not return to p1")
	}
}

func TestInvalidStackingCard(t *testing.T) {
	m := newPlayTestMatch(t)

	m.Rules.StackingEnabled = true
	m.PendingDraw = 4

	cards := []Card{
		{ID: "101", Color: Red, Type: Number, Value: 5},
		{ID: "102", Color: Red, Type: Skip},
		{ID: "103", Color: Red, Type: Reverse},
		{ID: "104", Color: WildColor, Type: Wild},
	}

	if err := m.Hands["p1"].Add(cards...); err != nil {
		t.Fatal(err)
	}

	for _, card := range cards {
		var chosenColor Color

		if card.Type == Wild {
			chosenColor = Blue
		}

		err := m.PlayCard("p1", card.ID, chosenColor)

		if err == nil {
			t.Errorf("illegal stacking accepted: %s", card.Type)
		}

		if !m.Hands["p1"].HasCard(card.ID) {
			t.Error("rejected card removed from hand")
		}
	}

	if m.PendingDraw != 4 {
		t.Error("penalty changed unexpectedly")
	}

	if m.CurrentPlayer() != "p1" {
		t.Error("turn changed unexpectedly")
	}
}
