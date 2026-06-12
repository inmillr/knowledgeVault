package handler

import (
	"encoding/json"
	"knowledgeVault/store"
	"net/http"
)

type NoteHandler struct {
	Store *store.NoteStore
}

// ----- GET Notes
func (h *NoteHandler) GetNotes(
	w http.ResponseWriter,
	r *http.Request,
) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(
		h.Store.List(),
	)
}

// ----- POST Notes
func (h *NoteHandler) CreateNote(
	w http.ResponseWriter,
	r *http.Request,
) {

	var req struct {
		Title    string `json:"title"`
		Category string `json:"category"`
		Content  string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	note := h.Store.Create(
		req.Title,
		req.Category,
		req.Content,
	)

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(note)
}
