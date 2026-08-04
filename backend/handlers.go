package main

import (
	"encoding/json"
	"net/http"
)

type Handlers struct {
	store *Store
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.store.List())
}

func (h *Handlers) create(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}
	if t.Title == "" {
		http.Error(w, "título é obrigatório", http.StatusBadRequest)
		return
	}
	if !validStatus(t.Status) {
		http.Error(w, "status inválido", http.StatusBadRequest)
		return
	}

	created, err := h.store.Create(t)
	if err != nil {
		http.Error(w, "erro ao salvar tarefa", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *Handlers) update(w http.ResponseWriter, r *http.Request, id string) {
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}
	t.ID = id
	if t.Title == "" {
		http.Error(w, "título é obrigatório", http.StatusBadRequest)
		return
	}
	if !validStatus(t.Status) {
		http.Error(w, "status inválido", http.StatusBadRequest)
		return
	}

	updated, err := h.store.Update(t)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

func (h *Handlers) delete(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.store.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
