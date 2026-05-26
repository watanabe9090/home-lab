# Configuration

All configuration is done through environment variables. Copy `.env.example` to `.env` and set the values below.

| Variable | Default | Description |
|---|---|---|
| `DB_HOST` | `localhost` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `oboe` | MySQL user |
| `DB_PASSWORD` | `oboe` | MySQL password |
| `DB_NAME` | `oboe` | MySQL database name |
| `DB_ROOT_PASSWORD` | — | MySQL root password (Docker only) |
| `API_PORT` | `8080` | Port the API listens on |
