# How Does It Work?

Dango Kuon uses a Go backend with a REST-style HTTP API and
cookie-based guest authentication.

The server manages rooms, player sessions, game logic and
match state. Clients communicate with the server using JSON.

## Running the Server

```bash
go run ./cmd/api
```

The development server listens on `http://localhost:8080`.

## Guest Authentication

### Create a Guest Session

```bash
curl -X POST http://localhost:8080/api/session/guest \
  -H "Content-Type: application/json" \
  -c /tmp/dango-p1.cookies \
  -d '{"username":"Yumee"}'
```

The server generates a unique player ID and a session cookie
valid for 24 hours.

### Check Your Session

```bash
curl http://localhost:8080/api/session/me \
  -b /tmp/dango-p1.cookies
```

### Create a Second Guest

```bash
curl -X POST http://localhost:8080/api/session/guest \
  -H "Content-Type: application/json" \
  -c /tmp/dango-p2.cookies \
  -d '{"username":"Dango"}'
```

## Room Management

### Create a Room

```bash
curl -X POST http://localhost:8080/api/rooms \
  -b /tmp/dango-p1.cookies
```

The server returns a six-character room code.

Replace `CODE` in the following examples with your room code.

### Join a Room

```bash
curl -X POST http://localhost:8080/api/rooms/CODE/join \
  -b /tmp/dango-p2.cookies
```

### Mark Yourself as Ready

```bash
curl -X PATCH http://localhost:8080/api/rooms/CODE/ready \
  -H "Content-Type: application/json" \
  -b /tmp/dango-p2.cookies \
  -d '{"ready":true}'
```

### Start the Game

Only the host can start a match. All other players must
be ready.

```bash
curl -X POST http://localhost:8080/api/rooms/CODE/start \
  -b /tmp/dango-p1.cookies
```

## Gameplay

### Retrieve Your Game State

```bash
curl http://localhost:8080/api/rooms/CODE/state \
  -b /tmp/dango-p1.cookies
```

Each player receives their own hand, opponents' card counts,
the current turn and the public match state.

### Play a Card

```bash
curl -X POST http://localhost:8080/api/rooms/CODE/play \
  -H "Content-Type: application/json" \
  -b /tmp/dango-p1.cookies \
  -d '{"card_id":"57"}'
```

Use a valid card ID from your hand during your turn.

### Play a Wild Card

```bash
curl -X POST http://localhost:8080/api/rooms/CODE/play \
  -H "Content-Type: application/json" \
  -b /tmp/dango-p1.cookies \
  -d '{"card_id":"96","color":"blue"}'
```

### Draw a Card

```bash
curl -X POST http://localhost:8080/api/rooms/CODE/draw \
  -b /tmp/dango-p1.cookies
```

### Resolve a Draw Penalty

```bash
curl -X POST http://localhost:8080/api/rooms/CODE/penalty \
  -b /tmp/dango-p1.cookies
```

## Current Limitations

- Sessions and matches are stored in memory.
- Restarting the server clears active sessions and rooms.
- Clients currently retrieve game updates through HTTP requests.
- Real-time WebSocket synchronization is planned.
- Persistent accounts are planned.