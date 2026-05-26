# lian-flashcards

A REST API for managing flashcard decks, built with Go and MySQL.

## Overview

The project exposes an HTTP API that lets you create and retrieve flashcard decks. Each deck holds a collection of cards, where every card has a front (question) and a back (answer).

## Tech stack

- **Go** — standard library `net/http` router (no external web framework)
- **GORM** — ORM for MySQL
- **MySQL 8** — persistence layer
- **Docker / Docker Compose** — containerized deployment

## Project structure

```
cmd/
  api/        → HTTP server entry point
  mcp/        → Model Context Protocol server (separate binary)
internal/
  config/     → Database connection setup
  domain/     → Entities (Deck, Card) and repository/service interfaces
  deck/       → Deck service (business logic) and HTTP handler
  repository/ → GORM implementations of the repository interfaces
```

The architecture follows a clean dependency flow:

```
handler → service → repository → database
```

All layers depend on the interfaces defined in `domain/`, never on each other's concrete types.

## API endpoints

| Method | Path                  | Description        |
|--------|-----------------------|--------------------|
| POST   | `/api/v1/decks`       | Create a deck      |
| GET    | `/api/v1/decks`       | List all decks     |
| GET    | `/api/v1/decks/{id}`  | Get a deck by ID   |
| PUT    | `/api/v1/decks/{id}`  | Update a deck      |

### Example — create a deck

```bash
curl -X POST http://localhost:8080/api/v1/decks \
  -H "Content-Type: application/json" \
  -d '{"name": "Japanese N5", "description": "Basic vocabulary"}'
```

### Example — list decks

```bash
curl http://localhost:8080/api/v1/decks
```

## Running with Docker (recommended)

1. Copy the environment file and set your values:

```bash
cp .env.example .env
```

2. Edit `.env`:

```env
DB_USER=oboe
DB_PASSWORD=your_password
DB_NAME=oboe
DB_ROOT_PASSWORD=your_root_password
API_PORT=8080
```

3. Start everything:

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080` once the database health check passes (roughly 30 seconds on first run).

## Running locally (without Docker)

Ensure a MySQL instance is running, then export the required variables before starting the server:

```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=oboe
export DB_PASSWORD=your_password
export DB_NAME=oboe

go run ./cmd/api
```

For hot-reload during development, [Air](https://github.com/air-verse/air) is pre-configured:

```bash
air
```

## Environment variables

| Variable           | Default     | Description                  |
|--------------------|-------------|------------------------------|
| `DB_HOST`          | `localhost` | MySQL host                   |
| `DB_PORT`          | `3306`      | MySQL port                   |
| `DB_USER`          | `oboe`      | MySQL user                   |
| `DB_PASSWORD`      | `oboe`      | MySQL password               |
| `DB_NAME`          | `oboe`      | MySQL database name          |
| `DB_ROOT_PASSWORD` | —           | MySQL root password (Docker) |
| `API_PORT`         | `8080`      | Port the API listens on      |

## Data models

**Deck**

```json
{
  "id": 1,
  "name": "Japanese N5",
  "description": "Basic vocabulary",
  "cards": []
}
```

**Card**

```json
{
  "id": 1,
  "deck_id": 1,
  "front": "犬",
  "back": "dog"
}
```
