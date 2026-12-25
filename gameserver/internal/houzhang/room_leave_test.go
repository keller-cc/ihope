package houzhang

import (
	"testing"
	"time"
)

func waitingRoom(id, code string, members ...Member) (*Manager, *Room) {
	mgr := NewManager(nil)
	r := &Room{
		ID: id, Code: code, HostID: members[0].UserID, Status: "open",
		MaxPlayers: 4, Rounds: 10, Members: members,
		subs: map[string][]*subscriber{}, manager: mgr, createdAt: time.Now(),
	}
	mgr.mu.Lock()
	mgr.rooms[r.ID] = r
	mgr.codes[r.Code] = r
	mgr.mu.Unlock()
	return mgr, r
}

func TestWaitingRoomDissolvesWhenLastMemberLeaves(t *testing.T) {
	mgr, r := waitingRoom("r1", "abc", Member{UserID: "u1", Username: "a", Seat: 0, IsHost: true, Connected: true})
	if err := r.Apply("u1", map[string]any{"type": "leave"}); err != nil {
		t.Fatal(err)
	}
	if got := mgr.GetByID("r1"); got != nil {
		t.Fatalf("expected room removed, still present status=%s members=%d", got.Status, len(got.Members))
	}
}

func TestWaitingRoomPromotesHostOnLeave(t *testing.T) {
	_, r := waitingRoom("r2", "def",
		Member{UserID: "u1", Username: "a", Seat: 0, IsHost: true, Connected: true},
		Member{UserID: "u2", Username: "b", Seat: 1, Connected: true},
	)
	if err := r.Apply("u1", map[string]any{"type": "leave"}); err != nil {
		t.Fatal(err)
	}
	if r.HostID != "u2" || len(r.Members) != 1 || !r.Members[0].IsHost {
		t.Fatalf("host=%s members=%+v", r.HostID, r.Members)
	}
}

func TestPlayingRoomKeepsSeatOnLeave(t *testing.T) {
	mgr, r := waitingRoom("r3", "ghi",
		Member{UserID: "u1", Username: "a", Seat: 0, Connected: true},
		Member{UserID: "u2", Username: "b", Seat: 1, Connected: true},
	)
	r.Status = "playing"
	r.Match = &Match{Phase: "play"}
	if err := r.Apply("u2", map[string]any{"type": "leave"}); err != nil {
		t.Fatal(err)
	}
	if mgr.GetByID("r3") == nil {
		t.Fatal("playing room must not dissolve")
	}
	if len(r.Members) != 2 {
		t.Fatalf("members want 2 got %d", len(r.Members))
	}
	for _, m := range r.Members {
		if m.UserID == "u2" && m.Connected {
			t.Fatal("leaver should be marked disconnected")
		}
	}
}
