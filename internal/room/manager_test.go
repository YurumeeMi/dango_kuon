package room

import "testing"

func createTestRoom(t *testing.T) (*Manager, *Room) {
	t.Helper()

	manager := NewManager()

	host := Player{
		ID:       "p1",
		Username: "Host",
	}

	r, err := manager.CreateRoom(host)
	if err != nil {
		t.Fatal(err)
	}

	return manager, r
}

func TestCreateRoom(t *testing.T) {
	_, r := createTestRoom(t)

	if len(r.Code) != 6 {
		t.Error("invalid room code length")
	}

	if r.HostID != "p1" {
		t.Error("incorrect host ID")
	}

	if len(r.Players) != 1 {
		t.Error("expected one player")
	}

	if r.Status != StatusWaiting {
		t.Error("room should be waiting")
	}

	if r.Settings != DefaultRoomSettings() {
		t.Error("incorrect default settings")
	}
}

func TestJoinRoom(t *testing.T) {
	manager, r := createTestRoom(t)

	player := Player{
		ID:       "p2",
		Username: "Yuhme",
	}

	updated, err := manager.JoinRoom(r.Code, player)
	if err != nil {
		t.Fatal(err)
	}

	if len(updated.Players) != 2 {
		t.Fatal("expected two players")
	}

	if updated.Players[1].Ready {
		t.Error("new player should not be ready")
	}

	_, err = manager.JoinRoom(r.Code, player)
	if err == nil {
		t.Error("dupli player was accepted")
	}

}

func TestStartGameRestrictions(t *testing.T) {
	manager, r := createTestRoom(t)

	if err := manager.StartGame(r.Code, "p1"); err == nil {
		t.Error("single-player start was accepted")
	}

	_, err := manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumeeeeee",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.StartGame(r.Code, "p1"); err == nil {
		t.Error("unready player was accepted")
	}

	_, err = manager.SetPlayerReady(r.Code, "p2", true)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.StartGame(r.Code, "p2"); err == nil {
		t.Error("non-host started the game")
	}

	updated, err := manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Status != StatusWaiting {
		t.Error("failed start changed room status")
	}
}

func TestStartGameCreatesMatch(t *testing.T) {
	manager, r := createTestRoom(t)

	_, err := manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumee",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.SetPlayerReady(r.Code, "p2", true)
	if err != nil {
		t.Fatal(err)
	}

	settings := DefaultRoomSettings()
	settings.StartingHandSize = 10

	if err := manager.UpdateRoomSettings(
		r.Code, "p1", settings,
	); err != nil {
		t.Fatal(err)
	}

	if err := manager.StartGame(r.Code, "p1"); err != nil {
		t.Fatal(err)
	}

	manager.mu.RLock()
	defer manager.mu.RUnlock()

	actualRoom := manager.rooms[r.Code]

	if actualRoom.Status != StatusInProgress {
		t.Fatal("room should be in progress")
	}

	if actualRoom.match == nil {
		t.Fatal("match was not initialized")
	}

	match := actualRoom.match

	if len(match.Hands) != 2 {
		t.Fatal("expected two player hands")
	}

	for _, id := range []string{"p1", "p2"} {
		hand, exists := match.Hands[id]

		if !exists {
			t.Fatalf("missing hand for %s", id)
		}

		if hand.Size() != 10 {
			t.Errorf("incorrect hand size for %s", id)
		}
	}

	if len(match.DiscardPile) != 1 {
		t.Error("expected one opening discard")
	}

	if len(match.DrawPile.Cards) != 75 {
		t.Error("incorrect remaining deck size")
	}
}

func TestHostTransfer(t *testing.T) {
	manager, r := createTestRoom(t)

	_, err := manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumee",
	})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := manager.LeaveRoom(r.Code, "p1")
	if err != nil {
		t.Fatal(err)
	}

	if updated.HostID != "p2" {
		t.Error("host ownership was not transferred")
	}

	if len(updated.Players) != 1 {
		t.Error("incorrect remaining player count")
	}
}

func TestEmptyRoomDeletion(t *testing.T) {
	manager, r := createTestRoom(t)

	updated, err := manager.LeaveRoom(r.Code, "p1")
	if err != nil {
		t.Fatal(err)
	}

	if updated != nil {
		t.Error("expected nil room after deletion")
	}

	_, err = manager.GetRoom(r.Code)
	if err == nil {
		t.Error("empty room still exists")
	}
}

func TestKickPlayer(t *testing.T) {
	manager, r := createTestRoom(t)

	_, err := manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumee",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.KickPlayer(r.Code, "p2", "p1")
	if err == nil {
		t.Error("non-host was allowed to kick")
	}

	_, err = manager.KickPlayer(r.Code, "p1", "p1")
	if err == nil {
		t.Error("host was allowed to kick themselves")
	}

	updated, err := manager.KickPlayer(r.Code, "p1", "p2")
	if err != nil {
		t.Fatal(err)
	}

	if len(updated.Players) != 1 {
		t.Fatal("expected one remaining player")
	}

	if updated.Players[0].ID != "p1" {
		t.Error("incorrect player removed")
	}
}

func TestRoomSnapshotIsolation(t *testing.T) {
	manager, r := createTestRoom(t)

	snapshot, err := manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	snapshot.Players[0].Username = "Modified"
	snapshot.HostID = "Modified"
	snapshot.Settings.MaxPlayers = 2

	original, err := manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if original.Players[0].Username != "Host" {
		t.Error("player data modified through snapshot")
	}

	if original.HostID != "p1" {
		t.Error("host ID modified through snapshot")
	}

	if original.Settings != DefaultRoomSettings() {
		t.Error("settings modified through snapshot")
	}
}

func TestRoomStackingIntegration(t *testing.T) {
	manager, r := createTestRoom(t)

	settings := DefaultRoomSettings()
	settings.StackingEnabled = true

	err := manager.UpdateRoomSettings(r.Code, "p1", settings)
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumee",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.SetPlayerReady(r.Code, "p2", true)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.StartGame(r.Code, "p1"); err != nil {
		t.Fatal(err)
	}

	manager.mu.RLock()
	defer manager.mu.RUnlock()

	match := manager.rooms[r.Code].match

	if match == nil {
		t.Fatal("match was not initialized")
	}

	if !match.Rules.StackingEnabled {
		t.Error("room stacking setting was not applied")
	}
}
