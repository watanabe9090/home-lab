# API Reference

Base URL: `http://localhost:{API_PORT}/api/v1`

## Decks

### Create a deck

```
POST /decks
```

**Body**

```json
{
  "name": "Japanese N5",
  "description": "Basic vocabulary"
}
```

**Example**

```bash
curl -X POST http://localhost:8080/api/v1/decks \
  -H "Content-Type: application/json" \
  -d '{"name": "Japanese N5", "description": "Basic vocabulary"}'
```

---

### List all decks

```
GET /decks
```

```bash
curl http://localhost:8080/api/v1/decks
```

---

### Get a deck

```
GET /decks/{id}
```

```bash
curl http://localhost:8080/api/v1/decks/1
```

---

### Update a deck

```
PUT /decks/{id}
```

```bash
curl -X PUT http://localhost:8080/api/v1/decks/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Japanese N5 (updated)"}'
```

---

## Cards

### Create a card

```
POST /decks/{deck_id}/cards
```

**Body**

```json
{
  "front": "犬",
  "back": "dog"
}
```

---

### List cards in a deck

```
GET /decks/{deck_id}/cards
```

---

### Get a card

```
GET /decks/{deck_id}/cards/{id}
```

---

## Revisions

### Submit a revision

Records the result of a study session for a card and updates its next review date.

```
POST /decks/{deck_id}/cards/{card_id}/revisions
```

**Body**

```json
{
  "rating": 4
}
```

`rating` is an integer from 0–5 following the SM-2 algorithm convention:
- `0–2` — failed recall (card is reset)
- `3` — recalled with difficulty
- `4` — recalled correctly
- `5` — recalled perfectly
