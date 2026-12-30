# How Does It Work?


We are using webhooks and normal https based protocols

How do we login as guest it?

```bash
curl http://localhost:8080/api/session/guest \
   -H "Content-Type: application/json" \
   -c /tmp/dango-p1.cookies \
   -d '{"username":"Yumee"}'
```

How we check our guest creds?

```bash
curl http://localhost:8080/api/session/me \
  -b /tmp/dango-p1.cookies
```

Create Room?
```bash
curl -i -X POST http://localhost:8080/api/rooms \
  -b /tmp/dango-p1.cookies
```

How to join as second player?

```bash
curl -i -X POST http://localhost:8080/api/rooms/{CODE}/join \
  -b /tmp/dango-p2.cookies
```

How to be Ready as second player?

```bash
curl -i -X PATCH http://localhost:8080/api/rooms/{CODE}/ready \
  -H "Content-Type: application/json" \
  -b /tmp/dango-p2.cookies \
  -d '{"ready":true}'
```

How to start the game?
```bash 
curl -i -X POST http://localhost:8080/api/rooms/L8UL22/start \
  -b /tmp/dango-p1.cookies
```