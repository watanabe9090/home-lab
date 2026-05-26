package revision

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/watanabe9090/oboe/internal/domain"
)

type RevisionHandler struct {
	revisionService domain.RevisionService
}

func NewRevisionHandler(revisionService domain.RevisionService) *RevisionHandler {
	return &RevisionHandler{revisionService: revisionService}
}

func (h *RevisionHandler) Create(w http.ResponseWriter, r *http.Request) {
	cardID, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid card id", http.StatusBadRequest)
		return
	}

	var body struct {
		Rating int `json:"rating"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		slog.Error("failed to decode revision body", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	rev, err := h.revisionService.Create(r.Context(), uint(cardID), body.Rating)
	if err != nil {
		slog.Error("failed to create revision", "card_id", cardID, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(rev)
}
