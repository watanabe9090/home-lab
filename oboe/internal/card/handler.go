package card

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/watanabe9090/oboe/internal/domain"
)

type CardHandler struct {
	cardService domain.CardService
}

func NewCardHandler(cardService domain.CardService) *CardHandler {
	return &CardHandler{cardService: cardService}
}

func (h *CardHandler) Create(w http.ResponseWriter, r *http.Request) {
	var card domain.Card
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		slog.Error("failed to decode card body", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.cardService.Create(r.Context(), &card); err != nil {
		slog.Error("failed to create card", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(card)
}

func (h *CardHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	cards, err := h.cardService.GetAll(r.Context())
	if err != nil {
		slog.Error("failed to get cards", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cards)
}

func (h *CardHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	card, err := h.cardService.Get(r.Context(), uint(id))
	if err != nil {
		slog.Error("failed to get card", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(card)
}

func (h *CardHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var card domain.Card
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		slog.Error("failed to decode card body", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	card.ID = uint(id)
	if err := h.cardService.Update(r.Context(), &card); err != nil {
		slog.Error("failed to update card", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(card)
}

func (h *CardHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.cardService.Delete(r.Context(), uint(id)); err != nil {
		slog.Error("failed to delete card", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
