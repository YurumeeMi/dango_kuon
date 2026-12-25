package room

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateRoomHandler(t *testing.T) {
	manager := NewManager()
	handler := NewHandler(manager)

	body := `{
		"player_id": "p1",
		"username": "Yumee"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/rooms",
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.CreateRoom(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s",
			rec.Code, rec.Body.String())
	}

	var room Room

	if err := json.NewDecoder(rec.Body).Decode(&room); err != nil {
		t.Fatal(err)
	}

	if room.HostID != "p1" {
		t.Error("incorrect host ID")
	}

	if len(room.Code) != 6 {
		t.Error("invalid room code")
	}

	if room.Status != StatusWaiting {
		t.Error("incorrect room status")
	}
}

func TestCreateRoomInvalidJSON(t *testing.T) {
	handler := NewHandler(NewManager())

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/rooms",
		strings.NewReader(`{invalid json}`),
	)

	rec := httptest.NewRecorder()

	handler.CreateRoom(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGetRoomHandler(t *testing.T) {
	manager, r := createTestRoom(t)
	handler := NewHandler(manager)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/rooms/"+r.Code,
		nil,
	)

	req.SetPathValue("code", r.Code)

	rec := httptest.NewRecorder()

	handler.GetRoom(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var result Room

	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Code != r.Code {
		t.Error("incorrect room returned")
	}
}

func TestGetRoomNotFound(t *testing.T) {
	handler := NewHandler(NewManager())

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/rooms/ABC123",
		nil,
	)

	req.SetPathValue("code", "ABC123")

	rec := httptest.NewRecorder()

	handler.GetRoom(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func performRequest(
	handler http.HandlerFunc,
	method string,
	code string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(
		method,
		"/api/rooms/"+code,
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("code", code)

	rec := httptest.NewRecorder()

	handler(rec, req)

	return rec
}

func TestJoinLeaveHandlers(t *testing.T) {
	manager, r := createTestRoom(t)
	handler := NewHandler(manager)

	rec := performRequest(
		handler.JoinRoom,
		http.MethodPost,
		r.Code,
		`{"player_id":"p2","username":"Yumee"}`,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("join failed: %s", rec.Body.String())
	}

	rec = performRequest(
		handler.LeaveRoom,
		http.MethodPost,
		r.Code,
		`{"player_id":"p2"}`,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("leave failed: %s", rec.Body.String())
	}

	updated, err := manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if len(updated.Players) != 1 {
		t.Error("unexpected player count")
	}
}

func TestKickPlayerHandler(t *testing.T) {
	manager, r := createTestRoom(t)
	handler := NewHandler(manager)

	_, err := manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumee",
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := performRequest(
		handler.KickPlayer,
		http.MethodDelete,
		r.Code,
		`{"host_id":"p1","target_id":"p2"}`,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("kick failed: %s", rec.Body.String())
	}

	updated, err := manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if len(updated.Players) != 1 {
		t.Error("player was not removed")
	}
}

func TestUpdateRoomSettingsHandler(t *testing.T) {
	manager, r := createTestRoom(t)
	handler := NewHandler(manager)

	body := `{
		"player_id": "p1",
		"settings": {
			"max_players": 8,
			"starting_hand_size": 10,
			"turn_timer_seconds": 60,
			"stacking_enabled": true
		}
	}`

	rec := performRequest(
		handler.UpdateRoomSettings,
		http.MethodPatch,
		r.Code,
		body,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("settings update failed: %s", rec.Body.String())
	}

	updated, err := manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	expected := RoomSettings{
		MaxPlayers:       8,
		StartingHandSize: 10,
		TurnTimerSeconds: 60,
		StackingEnabled:  true,
	}

	if updated.Settings != expected {
		t.Errorf("unexpected settings: %+v", updated.Settings)
	}
}

func TestStartGameHandler(t *testing.T) {
	manager, r := createTestRoom(t)
	handler := NewHandler(manager)

	_, err := manager.JoinRoom(r.Code, Player{
		ID:       "p2",
		Username: "Yumee",
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := performRequest(
		handler.SetPlayerReady,
		http.MethodPatch,
		r.Code,
		`{"player_id":"p2","ready":true}`,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("ready failed: %s", rec.Body.String())
	}

	rec = performRequest(
		handler.StartGame,
		http.MethodPost,
		r.Code,
		`{"player_id":"p1"}`,
	)

	if rec.Code != http.StatusOK {
		t.Fatalf("start failed: %s", rec.Body.String())
	}

	var result Room

	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	if result.Status != StatusInProgress {
		t.Error("game did not start")
	}
}

func TestInvalidJSONHandlers(t *testing.T) {
	manager, r := createTestRoom(t)
	handler := NewHandler(manager)

	tests := []struct {
		name    string
		method  string
		handler http.HandlerFunc
	}{
		{"Join", http.MethodPost, handler.JoinRoom},
		{"Leave", http.MethodPost, handler.LeaveRoom},
		{"Ready", http.MethodPatch, handler.SetPlayerReady},
		{"Kick", http.MethodDelete, handler.KickPlayer},
		{"Settings", http.MethodPatch, handler.UpdateRoomSettings},
		{"Start", http.MethodPost, handler.StartGame},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performRequest(
				tt.handler,
				tt.method,
				r.Code,
				`{invalid json}`,
			)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", rec.Code)
			}
		})
	}
}
