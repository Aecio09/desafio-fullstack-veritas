package main

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"sync"
)

// Status possíveis de uma tarefa
const (
	StatusTodo       = "a_fazer"
	StatusInProgress = "em_progresso"
	StatusDone       = "concluida"
)

var errNotFound = errors.New("tarefa nao encontrada")

type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// Store guarda as tarefas em memória e faz a persistência em arquivo JSON
type Store struct {
	mu     sync.Mutex
	tasks  []Task
	file   string
	nextID int
}

func NewStore(file string) *Store {
	s := &Store{file: file}
	s.load()
	return s
}

func (s *Store) load() {
	data, err := os.ReadFile(s.file)
	if err != nil {
		s.tasks = []Task{}
		return
	}
	if err := json.Unmarshal(data, &s.tasks); err != nil {
		s.tasks = []Task{}
		return
	}
	for _, t := range s.tasks {
		id, _ := strconv.Atoi(t.ID)
		if id >= s.nextID {
			s.nextID = id + 1
		}
	}
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.file, data, 0644)
}

func (s *Store) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Task{}, s.tasks...)
}

func (s *Store) Create(t Task) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	t.ID = strconv.Itoa(s.nextID)
	s.tasks = append(s.tasks, t)
	return t, s.save()
}

func (s *Store) Update(t Task) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.tasks {
		if s.tasks[i].ID == t.ID {
			s.tasks[i] = t
			return t, s.save()
		}
	}
	return Task{}, errNotFound
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return s.save()
		}
	}
	return errNotFound
}

func validStatus(status string) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	}
	return false
}
