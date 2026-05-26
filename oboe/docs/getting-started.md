# Getting Started

## With Docker (recommended)

1. Copy the environment file:

```bash
cp .env.example .env
```

2. Fill in your values in `.env`:

```env
DB_USER=oboe
DB_PASSWORD=your_password
DB_NAME=oboe
DB_ROOT_PASSWORD=your_root_password
API_PORT=8080
```

3. Start the stack:

```bash
docker compose up --build
```

The API is available at `http://localhost:8080` once the database health check passes (roughly 30 seconds on first run).

## Without Docker

Ensure a MySQL instance is running, export the required variables, then start the server:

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
