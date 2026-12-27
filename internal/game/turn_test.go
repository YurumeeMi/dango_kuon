package game

import "testing"

func newTurnTestMatch() *Match {
	return &Match{
		PlayerOrder: []string{"p1", "p2", "p3", "p4"},
		CurrentTurn: 0,
		Direction:   1,
	}
}

func TestNextTurn(t *testing.T) {
	m := newTurnTestMatch()

	m.NextTurn()

	if m.CurrentPlayer() != "p2" {
		t.Error("expected p2")
	}
}

func TestTurnWrapAround(t *testing.T) {
	m := newTurnTestMatch()

	m.CurrentTurn = 3
	m.NextTurn()

	if m.CurrentPlayer() != "p1" {
		t.Error("expected turn to wrap to p1")
	}
}

func TestReverseDirection(t *testing.T) {
	m := newTurnTestMatch()

	m.ReverseDirection()

	if m.Direction != -1 {
		t.Error("expected reversed direction")
	}

	m.NextTurn()

	if m.CurrentPlayer() != "p4" {
		t.Error("expected p4")
	}
}

func TestDoubleReverse(t *testing.T) {
	m := newTurnTestMatch()

	m.ReverseDirection()
	m.ReverseDirection()

	if m.Direction != 1 {
		t.Error("direction was not restored")
	}
}

func TestSkipTurn(t *testing.T) {
	m := newTurnTestMatch()

	m.SkipTurn()

	if m.CurrentPlayer() != "p3" {
		t.Error("expected p3 after skip")
	}
}

func TestReverseSkip(t *testing.T) {
	m := newTurnTestMatch()

	m.ReverseDirection()
	m.SkipTurn()

	if m.CurrentPlayer() != "p3" {
		t.Error("incorrect reverse skip")
	}
}

func TestTwoPlayerSkip(t *testing.T) {
	m := &Match{
		PlayerOrder: []string{"p1", "p2"},
		CurrentTurn: 0,
		Direction:   1,
	}

	m.SkipTurn()

	if m.CurrentPlayer() != "p1" {
		t.Error("expected some player after skip")
	}
}

func TestIsPlayerTurn(t *testing.T) {
	m := newTurnTestMatch()

	if !m.IsPlayerTurn("p1") {
		t.Error("expected p1's turn")
	}

	if m.IsPlayerTurn("p2") {
		t.Error("p2 should not have the turn")
	}

	if m.IsPlayerTurn("unknown") {
		t.Error("unknown player accepted")
	}
}
