package game

import "testing"

func newPlayTestMatch(t *testing.T) *Match {
	t.Helper()

	m := &Match{
		PlayerOrder:  []string{"p1", "p2", "p3", "p4"},
		CurrentTurn:  0,
		Direction:    1,
		CurrentColor: Red,
		Rules:        DefaultRules(),
		DrawPile:     NewDeck(),
		DiscardPile: []Card{
			{ID: "100", Color: Red, Type: Number, Value: 5},
		},
		Hands: map[string]*Hand{
			"p1": NewHand(),
			"p2": NewHand(),
			"p3": NewHand(),
			"p4": NewHand(),
		},
	}

	m.DrawPile.generateBaseDeck()

	for _, id := range m.PlayerOrder {
		err := m.Hands[id].Add(
			Card{
				ID:    "spare-" + id,
				Color: Blue,
				Type:  Number,
				Value: 9,
			},
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	return m
}

func TestPlayNumberCard(t *testing.T) {
	m := newPlayTestMatch(t)

	card := Card{
		ID:    "101",
		Color: Red,
		Type:  Number,
		Value: 8,
	}

	if err := m.Hands["p1"].Add(card); err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", ""); err != nil {
		t.Fatal(err)
	}

	if m.Hands["p1"].HasCard("101") {
		t.Error("played card still exists in hand")
	}

	top, err := m.TopCard()
	if err != nil {
		t.Fatal(err)
	}

	if top != card {
		t.Error("incorrect discard card")
	}

	if m.CurrentPlayer() != "p2" {
		t.Error("turn did not advance")
	}
}

func TestIllegalPlay(t *testing.T) {
	m := newPlayTestMatch(t)

	err := m.PlayCard("p1", "spare-p1", "")

	if err == nil {
		t.Fatal("illegal card was accepted")
	}

	if m.Hands["p1"].Size() != 1 {
		t.Error("hand changed after illegal move")
	}

	if len(m.DiscardPile) != 1 {
		t.Error("discard pile changed after illegal move")
	}

	if m.CurrentPlayer() != "p1" {
		t.Error("turn changed after illegal move")
	}
}

func TestPlaySkip(t *testing.T) {
	m := newPlayTestMatch(t)

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: Red, Type: Skip},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", ""); err != nil {
		t.Fatal(err)
	}

	if m.CurrentPlayer() != "p3" {
		t.Error("expected p2 to be skipped")
	}
}

func TestPlayReverse(t *testing.T) {
	m := newPlayTestMatch(t)

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: Red, Type: Reverse},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", ""); err != nil {
		t.Fatal(err)
	}

	if m.Direction != -1 {
		t.Error("direction was not reversed")
	}

	if m.CurrentPlayer() != "p4" {
		t.Error("expected p4 after reverse")
	}
}

func TestPlayDrawTwo(t *testing.T) {
	m := newPlayTestMatch(t)

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: Red, Type: DrawTwo},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", ""); err != nil {
		t.Fatal(err)
	}

	if m.PendingDraw != 2 {
		t.Fatal("expected pending draw of 2")
	}

	if m.CurrentPlayer() != "p2" {
		t.Fatal("incorrect penalty recipient")
	}

	if err := m.ResolvePenalty("p2"); err != nil {
		t.Fatal(err)
	}

	if m.Hands["p2"].Size() != 3 {
		t.Error("player did not receive two cards")
	}

	if m.PendingDraw != 0 {
		t.Error("penalty was not cleared")
	}

	if m.CurrentPlayer() != "p3" {
		t.Error("penalized player should lose their turn")
	}

	if len(m.DrawPile.Cards) != 94 {
		t.Error("incorrect draw pile size")
	}
}

func TestPlayWild(t *testing.T) {
	m := newPlayTestMatch(t)

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: WildColor, Type: Wild},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", Green); err != nil {
		t.Fatal(err)
	}

	if m.CurrentColor != Green {
		t.Error("wild card failed to change color")
	}

	if m.CurrentPlayer() != "p2" {
		t.Error("turn did not advance")
	}
}

func TestInvalidWildColor(t *testing.T) {
	m := newPlayTestMatch(t)

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: WildColor, Type: Wild},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = m.PlayCard("p1", "101", Color("purple"))

	if err == nil {
		t.Fatal("invalid color accepted")
	}

	if !m.Hands["p1"].HasCard("101") {
		t.Error("wild card removed after invalid play")
	}

	if m.CurrentColor != Red {
		t.Error("active color changed after invalid play")
	}
}

func TestPlayerWins(t *testing.T) {
	m := newPlayTestMatch(t)

	m.Hands["p1"] = NewHand()

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: Red, Type: Number, Value: 7},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", ""); err != nil {
		t.Fatal(err)
	}

	if m.Winner != "p1" {
		t.Error("winner was not declared")
	}

	if !m.Hands["p1"].IsEmpty() {
		t.Error("winner should have an empty hand")
	}

	if err := m.PlayCard("p2", "spare-p2", ""); err == nil {
		t.Error("move accepted after match ended")
	}
}

func TestPendingPenaltyRestrictions(t *testing.T) {
	m := newPlayTestMatch(t)

	m.PendingDraw = 2

	err := m.Hands["p1"].Add(
		Card{ID: "101", Color: Red, Type: Number, Value: 3},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := m.PlayCard("p1", "101", ""); err == nil {
		t.Error("play accepted during pending penalty")
	}

	if err := m.ResolvePenalty("p2"); err == nil {
		t.Error("wrong player resolved penalty")
	}

	if m.PendingDraw != 2 {
		t.Error("penalty changed unexpectedly")
	}
}

func TestNoPendingPenalty(t *testing.T) {
	m := newPlayTestMatch(t)

	if err := m.ResolvePenalty("p1"); err == nil {
		t.Error("resolved nonexistent penalty")
	}
}
