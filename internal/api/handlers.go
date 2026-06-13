package api

import (
	"encoding/json"
	"net/http"

	"github.com/soorajsomans/golens/internal/storage"
)

type Handler struct {
	repo storage.SnapshotRepository
}

func NewHandler(repo storage.SnapshotRepository) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write([]byte("ok"))
}

func (h *Handler) Runtime(w http.ResponseWriter, r *http.Request) {
	snapshot, err := h.repo.GetLatest()

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(snapshot)
}
