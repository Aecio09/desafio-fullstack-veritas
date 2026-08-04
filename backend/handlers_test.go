package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	return NewStore(filepath.Join(t.TempDir(), "tasks.json"))
}

func TestCreateAndList(t *testing.T) {
	h := &Handlers{store: newTestStore(t)}

	body := bytes.NewBufferString(`{"title":"Estudar Go","description":"","status":"a_fazer"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()
	h.create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("esperava 201, veio %d", rec.Code)
	}

	var created Task
	json.NewDecoder(rec.Body).Decode(&created)
	if created.ID == "" {
		t.Fatal("tarefa criada sem id")
	}

	req = httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec = httptest.NewRecorder()
	h.list(rec, req)

	var tasks []Task
	json.NewDecoder(rec.Body).Decode(&tasks)
	if len(tasks) != 1 || tasks[0].Title != "Estudar Go" {
		t.Fatalf("esperava 1 tarefa, veio %d", len(tasks))
	}
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	h := &Handlers{store: newTestStore(t)}

	body := bytes.NewBufferString(`{"title":"","status":"a_fazer"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()
	h.create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
}

func TestCreateRejectsInvalidStatus(t *testing.T) {
	h := &Handlers{store: newTestStore(t)}

	body := bytes.NewBufferString(`{"title":"Tarefa","status":"invalido"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()
	h.create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	h := &Handlers{store: newTestStore(t)}

	body := bytes.NewBufferString(`{"title":"Tarefa","status":"a_fazer"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder()
	h.create(rec, req)

	var created Task
	json.NewDecoder(rec.Body).Decode(&created)

	// atualiza o status
	body = bytes.NewBufferString(`{"title":"Tarefa","status":"concluida"}`)
	req = httptest.NewRequest(http.MethodPut, "/tasks/"+created.ID, body)
	rec = httptest.NewRecorder()
	h.update(rec, req, created.ID)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", rec.Code)
	}

	var updated Task
	json.NewDecoder(rec.Body).Decode(&updated)
	if updated.Status != "concluida" {
		t.Fatalf("status nao atualizado: %s", updated.Status)
	}

	// exclui
	req = httptest.NewRequest(http.MethodDelete, "/tasks/"+created.ID, nil)
	rec = httptest.NewRecorder()
	h.delete(rec, req, created.ID)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("esperava 204, veio %d", rec.Code)
	}

	if len(h.store.List()) != 0 {
		t.Fatal("esperava lista vazia após excluir")
	}
}

func TestUpdateNotFound(t *testing.T) {
	h := &Handlers{store: newTestStore(t)}

	body := bytes.NewBufferString(`{"title":"Tarefa","status":"a_fazer"}`)
	req := httptest.NewRequest(http.MethodPut, "/tasks/999", body)
	rec := httptest.NewRecorder()
	h.update(rec, req, "999")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperava 404, veio %d", rec.Code)
	}
}
