# oboe

A REST API for managing flashcard decks with spaced-repetition learning, built with Go and MySQL.

## What it does

oboe lets you create and study flashcard decks. Each deck holds cards with a front (question) and back (answer). A built-in spaced-repetition engine schedules reviews based on your performance, so you study cards right before you forget them.

## Tech stack

| | |
|---|---|
| **Language** | Go (standard library `net/http`) |
| **ORM** | GORM |
| **Database** | MySQL 8 |
| **Deployment** | Docker / Docker Compose |
| **Dev** | Air (hot-reload) |
