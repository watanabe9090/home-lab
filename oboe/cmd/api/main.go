package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/watanabe9090/oboe/internal/card"
	"github.com/watanabe9090/oboe/internal/config"
	"github.com/watanabe9090/oboe/internal/deck"
	"github.com/watanabe9090/oboe/internal/middleware"
	"github.com/watanabe9090/oboe/internal/repository"
	"github.com/watanabe9090/oboe/internal/revision"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	db, err := config.OpenMysqlConnection()
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	if err := config.RunMigrations(db,
		&repository.DeckDB{},
		&repository.CardDB{},
		&repository.RevisionDB{},
	); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	deckRepo := repository.NewDeckRepository(db)
	deckService := deck.NewDeckService(deckRepo)
	deckHandler := deck.NewDeckHandler(deckService)

	cardRepo := repository.NewCardRepository(db)
	cardService := card.NewCardService(cardRepo)
	cardHandler := card.NewCardHandler(cardService)

	revisionRepo := repository.NewRevisionRepository(db)
	revisionService := revision.NewRevisionService(cardRepo, revisionRepo)
	revisionHandler := revision.NewRevisionHandler(revisionService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/decks", deckHandler.Create)
	mux.HandleFunc("GET /api/v1/decks", deckHandler.GetAll)
	mux.HandleFunc("GET /api/v1/decks/{id}", deckHandler.Get)
	mux.HandleFunc("PUT /api/v1/decks/{id}", deckHandler.Update)
	mux.HandleFunc("GET /api/v1/decks/{id}/due", deckHandler.GetDue)

	mux.HandleFunc("POST /api/v1/cards", cardHandler.Create)
	mux.HandleFunc("GET /api/v1/cards", cardHandler.GetAll)
	mux.HandleFunc("GET /api/v1/cards/{id}", cardHandler.Get)
	mux.HandleFunc("PUT /api/v1/cards/{id}", cardHandler.Update)
	mux.HandleFunc("DELETE /api/v1/cards/{id}", cardHandler.Delete)

	mux.HandleFunc("POST /api/v1/cards/{id}/revisions", revisionHandler.Create)

	port := "8080"

	handler := middleware.CORS(middleware.Auth(middleware.Logging(logger)(mux)))
	slog.Info("server starting", "port", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
