package room

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dango_kuon/internal/session"
)

type testGuest struct {
	auth   *session.Handler
	cookie *http.Cookie
	id     string
}

func guest(t *testing.T, name string) testGuest {
	t.Helper()

	sm := session.NewManager()

	s, token, err := sm.CreateGuest(name)
	if err != nil {
		t.Fatal(err)
	}

	return testGuest{
		auth: session.NewHandler(sm, false),
		cookie: &http.Cookie{
			Name:  session.CookieName,
			Value: token,
		},
		id: s.PlayerID,
	}
}

func (g testGuest) call(
	t *testing.T,
	fn http.HandlerFunc,
	method, code, body string,
	want int,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(
		method,
		"/api/rooms/"+code,
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("code", code)
	req.AddCookie(g.cookie)

	rec := httptest.NewRecorder()

	g.auth.RequireAuth(fn).ServeHTTP(rec, req)

	if rec.Code != want {
		t.Fatalf("expected %d, got %d: %s",
			want, rec.Code, rec.Body.String())
	}

	return rec
}

func lobby(t *testing.T) (*Handler, testGuest, Room) {
	t.Helper()

	h := NewHandler(NewManager())
	host := guest(t, "Host")

	rec := host.call(
		t, h.CreateRoom, "POST", "", "", 201,
	)

	var r Room

	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}

	return h, host, r
}

func TestCreateRoomHandler(t *testing.T) {
	_, host, r := lobby(t)

	if r.HostID != host.id {
		t.Error("incorrect host ID")
	}

	if len(r.Code) != 6 {
		t.Error("invalid room code")
	}

	if r.Status != StatusWaiting {
		t.Error("incorrect room status")
	}

	if len(r.Players) != 1 {
		t.Fatal("expected one player")
	}

	if r.Players[0].Username != "Host" {
		t.Error("incorrect host username")
	}
}

func TestCreateRoomInvalidJSON(t *testing.T) {
	h := NewHandler(NewManager())
	host := guest(t, "Host")

	host.call(t, h.CreateRoom, "POST", "", "{", 400)
}

func TestCreateRoomUnauthorized(t *testing.T) {
	h := NewHandler(NewManager())

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/rooms",
		nil,
	)

	rec := httptest.NewRecorder()

	h.CreateRoom(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGetRoomHandler(t *testing.T) {
	h, host, r := lobby(t)

	rec := host.call(
		t, h.GetRoom, "GET", r.Code, "", 200,
	)

	var got Room

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	if got.Code != r.Code {
		t.Error("incorrect room returned")
	}
}

func TestGetRoomNotFound(t *testing.T) {
	h := NewHandler(NewManager())
	host := guest(t, "Host")

	host.call(t, h.GetRoom, "GET", "ABC123", "", 404)
}

func TestJoinLeaveHandlers(t *testing.T) {
	h, host, r := lobby(t)
	p := guest(t, "Yumee")

	p.call(t, h.JoinRoom, "POST", r.Code, "", 200)

	joined, err := h.Manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if len(joined.Players) != 2 {
		t.Fatal("expected two players")
	}

	if joined.Players[1].ID != p.id {
		t.Error("incorrect joining player")
	}

	p.call(t, h.LeaveRoom, "POST", r.Code, "", 200)

	got, err := h.Manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Players) != 1 || got.Players[0].ID != host.id {
		t.Fatal("incorrect remaining players")
	}
}

func TestKickPlayerHandler(t *testing.T) {
	h, host, r := lobby(t)
	p := guest(t, "Yumee")

	p.call(t, h.JoinRoom, "POST", r.Code, "", 200)

	body := `{"target_id":"` + p.id + `"}`

	host.call(t, h.KickPlayer, "DELETE", r.Code, body, 200)

	got, err := h.Manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Players) != 1 || got.Players[0].ID != host.id {
		t.Fatal("wrong player kicked")
	}
}

func TestNonHostCannotKick(t *testing.T) {
	h, host, r := lobby(t)
	p := guest(t, "Yumee")

	p.call(t, h.JoinRoom, "POST", r.Code, "", 200)

	body := `{"target_id":"` + host.id + `"}`

	p.call(t, h.KickPlayer, "DELETE", r.Code, body, 400)

	got, err := h.Manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Players) != 2 {
		t.Error("unauthorized kick changed room")
	}
}

func TestUpdateRoomSettingsHandler(t *testing.T) {
	h, host, r := lobby(t)

	body := `{
        "settings": {
            "max_players": 8,
            "starting_hand_size": 10,
            "turn_timer_seconds": 60,
            "stacking_enabled": true
        }
    }`

	host.call(
		t, h.UpdateRoomSettings, "PATCH", r.Code, body, 200,
	)

	got, err := h.Manager.GetRoom(r.Code)
	if err != nil {
		t.Fatal(err)
	}

	expected := RoomSettings{
		MaxPlayers:       8,
		StartingHandSize: 10,
		TurnTimerSeconds: 60,
		StackingEnabled:  true,
	}

	if got.Settings != expected {
		t.Errorf("unexpected settings: %+v", got.Settings)
	}
}

func TestStartGameHandler(t *testing.T) {
	h, host, r := lobby(t)
	p := guest(t, "Yumee")

	p.call(t, h.JoinRoom, "POST", r.Code, "", 200)

	p.call(
		t, h.SetPlayerReady, "PATCH",
		r.Code, `{"ready":true}`, 200,
	)

	rec := host.call(
		t, h.StartGame, "POST", r.Code, "", 200,
	)

	var got Room

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	if got.Status != StatusInProgress {
		t.Fatal("match did not start")
	}
}

func TestNonHostCannotStart(t *testing.T) {
	h, _, r := lobby(t)
	p := guest(t, "Yumee")

	p.call(t, h.JoinRoom, "POST", r.Code, "", 200)

	p.call(
		t, h.SetPlayerReady, "PATCH",
		r.Code, `{"ready":true}`, 200,
	)

	p.call(t, h.StartGame, "POST", r.Code, "", 400)
}

func TestMissingReadyField(t *testing.T) {
	h, host, r := lobby(t)

	host.call(
		t, h.SetPlayerReady, "PATCH", r.Code, `{}`, 400,
	)
}

func TestRejectSuppliedPlayerID(t *testing.T) {
	h, _, r := lobby(t)
	p := guest(t, "Yumee")

	p.call(
		t, h.JoinRoom, "POST", r.Code,
		`{"player_id":"fake","username":"Fake"}`, 400,
	)
}

func TestInvalidJSONHandlers(t *testing.T) {
	h, host, r := lobby(t)

	tests := []struct {
		name   string
		method string
		fn     http.HandlerFunc
	}{
		{"Join", "POST", h.JoinRoom},
		{"Leave", "POST", h.LeaveRoom},
		{"Ready", "PATCH", h.SetPlayerReady},
		{"Kick", "DELETE", h.KickPlayer},
		{"Settings", "PATCH", h.UpdateRoomSettings},
		{"Start", "POST", h.StartGame},
		{"Play", "POST", h.PlayCard},
		{"Draw", "POST", h.DrawCard},
		{"Penalty", "POST", h.ResolvePenalty},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			host.call(
				t, tc.fn, tc.method,
				r.Code, `{invalid json}`, 400,
			)
		})
	}
}
