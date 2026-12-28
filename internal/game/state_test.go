package game

import "testing"

func TestGetState(t *testing.T) {
	m := newPlayTestMatch(t)

	state, err := m.GetState("p1")
	if err != nil {
		t.Fatal(err)
	}

	if len(state.Players) != 4 {
		t.Error("incorrect player count")
	}

	if len(state.Hand) != 1 {
		t.Error("incorrect hand size")
	}

	if state.CurrentPlayer != "p1" {
		t.Error("incorrect current player")
	}

	if !state.YourTurn {
		t.Error("expected player's turn")
	}

	if state.GameOver {
		t.Error("match should still be active")
	}

	if state.DrawPileCount != 96 {
		t.Error("incorrect draw pile count")
	}
}

func TestGetStateUnknownPlayer(t *testing.T) {
	m := newPlayTestMatch(t)

	state, err := m.GetState("unknown")

	if err == nil {
		t.Error("unknown player received game state")
	}

	if state != nil {
		t.Error("expected nil state")
	}
}

func TestStatePrivacy(t *testing.T) {
	m := newPlayTestMatch(t)

	for _, id := range m.PlayerOrder {
		state, err := m.GetState(id)
		if err != nil {
			t.Fatal(err)
		}

		if len(state.Hand) != m.Hands[id].Size() {
			t.Fatal("incorrect private hand size")
		}

		for _, card := range state.Hand {
			if !m.Hands[id].HasCard(card.ID) {
				t.Errorf("private card leaked to %s", id)
			}
		}
	}
}

func TestStateIsolation(t *testing.T) {
	m := newPlayTestMatch(t)

	state, err := m.GetState("p1")
	if err != nil {
		t.Fatal(err)
	}

	state.Hand[0].Color = Green
	state.Players[0].ID = "modified"
	state.TopCard.Color = Yellow

	if m.Hands["p1"].Cards()[0].Color != Blue {
		t.Error("internal hand modified")
	}

	if m.PlayerOrder[0] != "p1" {
		t.Error("internal player order modified")
	}

	top, err := m.TopCard()
	if err != nil {
		t.Fatal(err)
	}

	if top.Color != Red {
		t.Error("internal discard modified")
	}
}

func TestStateAfterVictory(t *testing.T) {
	m := newPlayTestMatch(t)

	m.Winner = "p1"

	state, err := m.GetState("p1")
	if err != nil {
		t.Fatal(err)
	}

	if !state.GameOver {
		t.Error("expected finished match")
	}

	if state.Winner != "p1" {
		t.Error("incorrect winner")
	}

	if state.YourTurn {
		t.Error("finished match should not allow turns")
	}
}
