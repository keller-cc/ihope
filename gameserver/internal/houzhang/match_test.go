package houzhang

import (
	"math/rand"
	"testing"
)

func TestNewMatchStartsWithHands(t *testing.T) {
	players := []Player{
		{UserID: "a", Username: "A"},
		{UserID: "b", Username: "B"},
		{UserID: "c", Username: "C"},
		{UserID: "d", Username: "D"},
	}
	m := NewMatch(players, rand.New(rand.NewSource(2)))
	if m.Round != 1 || m.Phase == "" {
		t.Fatalf("bad start %#v", m.Phase)
	}
	for _, p := range m.Players {
		if p.Cash != 14 || p.Renqing != 4 {
			t.Fatalf("start resources %+v", p)
		}
		if len(p.Hand) < 3 {
			t.Fatalf("start hand %d", len(p.Hand))
		}
	}
}

func TestSkipPlayThenRollMoves(t *testing.T) {
	players := []Player{
		{UserID: "a", Username: "A"},
		{UserID: "b", Username: "B"},
		{UserID: "c", Username: "C"},
		{UserID: "d", Username: "D"},
	}
	m := NewMatch(players, rand.New(rand.NewSource(3)))
	uid := m.Players[m.TurnSeat].UserID
	if m.Phase == "discard" {
		t.Skip("discard on start")
	}
	if err := m.Apply(uid, map[string]any{"type": "skip_play"}); err != nil {
		t.Fatal(err)
	}
	if err := m.Apply(uid, map[string]any{"type": "roll"}); err != nil {
		t.Fatal(err)
	}
	if m.Players[m.seatOf(uid)].Pos == 0 && m.Phase == "roll" {
		t.Fatal("expected movement or land choice")
	}
}

func TestUnpaidDebtClearsOnNextOwnTurn(t *testing.T) {
	players := []Player{
		{UserID: "a", Username: "A"},
		{UserID: "b", Username: "B"},
		{UserID: "c", Username: "C"},
		{UserID: "d", Username: "D"},
	}
	m := NewMatch(players, rand.New(rand.NewSource(4)))
	seat := m.TurnSeat
	m.Players[seat].Cash = 0
	m.Players[seat].Renqing = 0
	m.Players[seat].Debt = 6
	uid := m.Players[seat].UserID
	if m.Phase == "discard" {
		t.Skip("discard on start")
	}
	if err := m.Apply(uid, map[string]any{"type": "skip_play"}); err != nil {
		t.Fatal(err)
	}
	if err := m.Apply(uid, map[string]any{"type": "roll"}); err != nil {
		t.Fatal(err)
	}
	for m.TurnSeat == seat && m.Phase != "ended" {
		if m.Await == nil {
			t.Fatal("stuck without await")
		}
		if err := m.AutoDefault(); err != nil {
			t.Fatal(err)
		}
	}
	if m.Players[seat].Debt != 0 {
		t.Fatalf("debt should clear, got %d", m.Players[seat].Debt)
	}
}
