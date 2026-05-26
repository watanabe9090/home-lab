package deck

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/watanabe9090/oboe/internal/domain"
)

type DeckHandler struct {
	deckService domain.DeckService
}

func NewDeckHandler(deckService domain.DeckService) *DeckHandler {
	return &DeckHandler{deckService: deckService}
}

func (h *DeckHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body domain.Deck
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		slog.Error("failed to decode deck body", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.deckService.Create(r.Context(), &body); err != nil {
		slog.Error("failed to create deck", "error", err)
		http.Error(w, "failed to create deck", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(body)
}

func (h *DeckHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	decks, err := h.deckService.GetAll(r.Context())
	if err != nil {
		slog.Error("failed to get decks", "error", err)
		http.Error(w, "failed to get decks", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(decks)
}

func (h *DeckHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	deck, err := h.deckService.Get(r.Context(), uint(id))
	if err != nil {
		slog.Error("failed to get deck", "id", id, "error", err)
		http.Error(w, "deck not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(deck)
}

func (h *DeckHandler) GetDue(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	cards, err := h.deckService.GetDue(r.Context(), uint(id))
	if err != nil {
		slog.Error("failed to get due cards", "deck_id", id, "error", err)
		http.Error(w, "failed to get due cards", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cards)
}

func (h *DeckHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var body domain.Deck
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		slog.Error("failed to decode deck body", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	body.ID = uint(id)
	if err := h.deckService.Update(r.Context(), &body); err != nil {
		slog.Error("failed to update deck", "id", id, "error", err)
		http.Error(w, "failed to update deck", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}
