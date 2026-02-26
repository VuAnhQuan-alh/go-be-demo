package store

import (
	"errors"
	"strings"
	"sync"
)

// Todo represents a basic task item stored in memory.
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// Store maintains an in-memory collection of todos.
type Store struct {
	mu     sync.Mutex
	nextID int
	todos  []Todo
}

// New creates a Store with its identifier counter initialized.
func New() *Store {
	return &Store{nextID: 1}
}

// AddTodo inserts a new todo item and returns the persisted record.
func (s *Store) AddTodo(title string) (Todo, error) {
	cleaned := strings.TrimSpace(title)
	if cleaned == "" {
		return Todo{}, errors.New("title is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	todo := Todo{ID: s.nextID, Title: cleaned}
	s.nextID++
	s.todos = append(s.todos, todo)
	return todo, nil
}

// ListTodos returns a copy of the stored todos to preserve encapsulation.
func (s *Store) ListTodos() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	copied := make([]Todo, len(s.todos))
	copy(copied, s.todos)
	return copied
}
