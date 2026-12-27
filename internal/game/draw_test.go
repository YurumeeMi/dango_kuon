package game

import "testing"

func TestVoluntaryDraw(t *testing.T) {
	m := newPlayTestMatch(t)

	before := m.Hands["p1"].Size()

	card, err := m.DrawCard("p1")
	if err != nil {
		t.Fatal(err)
	}

	if m.Hands["p1"].Size() != before+1 {
		t.Error("hand size did not increase")
	}

	if !m.Hands["p1"].HasCard(card.ID) {
		t.Error("drawn card missing from hand")
	}

	if m.CurrentPlayer() != "p2" {
		t.Error("turn did not advance")
	}
}

func TestDrawWrongTurn(t *testing.T) {
	m := newPlayTestMatch(t)

	_, err := m.DrawCard("p2")
	if err == nil {
		t.Error("drawing outside turn was accepted")
	}
}

func TestDrawDuringPenalty(t *testing.T) {
	m := newPlayTestMatch(t)

	m.PendingDraw = 2

	_, err := m.DrawCard("p1")
	if err == nil {
		t.Error("voluntary draw accepted during penalty")
	}
}

func TestRecycleDiscardPile(t *testing.T) {
	m := newPlayTestMatch(t)

	m.DrawPile = NewDeck()

	m.DiscardPile = []Card{
		{ID: "1", Color: Red, Type: Number, Value: 3},
		{ID: "2", Color: Blue, Type: Number, Value: 7},
		{ID: "3", Color: Green, Type: Number, Value: 5},
	}

	m.CurrentColor = Green

	if err := m.recycleDiscardPile(); err != nil {
		t.Fatal(err)
	}

	if len(m.DrawPile.Cards) != 2 {
		t.Error("incorrect recycled deck size")
	}

	if len(m.DiscardPile) != 1 {
		t.Fatal("incorrect discard pile size")
	}

	if m.DiscardPile[0].ID != "3" {
		t.Error("top discard was not preserved")
	}
}

func TestDrawWithAutomaticRecycling(t *testing.T) {
	m := newPlayTestMatch(t)

	m.DrawPile = NewDeck()

	m.DiscardPile = []Card{
		{ID: "1", Color: Blue, Type: Number, Value: 4},
		{ID: "2", Color: Red, Type: Number, Value: 5},
	}

	card, err := m.DrawCard("p1")
	if err != nil {
		t.Fatal(err)
	}

	if card.ID != "1" {
		t.Error("incorrect recycled card drawn")
	}

	if len(m.DiscardPile) != 1 {
		t.Error("opening discard was not preserved")
	}
}

func TestInsufficientCards(t *testing.T) {
	m := newPlayTestMatch(t)

	m.DrawPile = NewDeck()

	_, err := m.DrawCard("p1")
	if err == nil {
		t.Error("expected insufficient cards error")
	}

	if m.CurrentPlayer() != "p1" {
		t.Error("failed draw changed turn")
	}
}
