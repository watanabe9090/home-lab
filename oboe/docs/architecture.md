# Architecture

## Layer overview

```
handler → service → repository → database
```

Each layer depends only on the interfaces defined in `internal/domain/`, never on another layer's concrete types.

| Layer | Package | Responsibility |
|---|---|---|
| Handler | `internal/{deck,card,revision}/handler.go` | Parse request, call service, write response |
| Service | `internal/{deck,card,revision}/service.go` | Business rules and spaced-repetition logic |
| Repository | `internal/repository/` | GORM data access — no business logic |
| Domain | `internal/domain/` | Entities and interfaces shared across layers |

## Directory structure

```
cmd/
  api/          → HTTP server entry point (wires dependencies, no logic)
  mcp/          → Model Context Protocol server (separate binary)
internal/
  config/       → Database connection setup
  domain/       → Entities (Deck, Card, Revision) and repository/service interfaces
  deck/         → Deck handler and service
  card/         → Card handler and service
  revision/     → Revision handler and service (SM-2 scheduling)
  repository/   → GORM implementations of repository interfaces
  middleware/   → Auth, CORS, logging
```

## Spaced repetition

Card scheduling uses the [SM-2 algorithm](https://www.supermemo.com/en/blog/application-of-a-computer-to-improve-the-results-obtained-in-working-with-the-supermemo-method). After each revision, the service recalculates `ease_factor` and `interval` based on the user's rating (0–5), then sets `due_at` accordingly. Cards rated below 3 restart their interval from day 1.
