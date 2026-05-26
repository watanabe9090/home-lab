# Data Models

## Deck

```json
{
  "id": 1,
  "name": "Japanese N5",
  "description": "Basic vocabulary",
  "cards": []
}
```

## Card

```json
{
  "id": 1,
  "deck_id": 1,
  "front": "犬",
  "back": "dog",
  "ease_factor": 2.5,
  "interval": 1,
  "due_at": "2026-05-26T00:00:00Z"
}
```

| Field | Description |
|---|---|
| `ease_factor` | SM-2 ease factor; starts at 2.5, adjusted after each revision |
| `interval` | Days until the next review |
| `due_at` | Timestamp when the card is next due for review |

## Revision

```json
{
  "id": 1,
  "card_id": 1,
  "rating": 4,
  "reviewed_at": "2026-05-25T10:00:00Z"
}
```
