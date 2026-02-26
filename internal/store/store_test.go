package store

import "testing"

func TestAddTodo(t *testing.T) {
	s := New()

	todo, err := s.AddTodo("  write tests  ")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if todo.ID != 1 {
		t.Fatalf("expected id 1, got %d", todo.ID)
	}

	if todo.Title != "write tests" {
		t.Fatalf("expected trimmed title, got %q", todo.Title)
	}

	if todo.Completed {
		t.Fatalf("expected new todo to be incomplete")
	}
}

func TestAddTodoRequiresTitle(t *testing.T) {
	s := New()
	if _, err := s.AddTodo("   "); err == nil {
		t.Fatalf("expected error for empty title")
	}
}

func TestListTodosReturnsCopy(t *testing.T) {
	s := New()
	first, _ := s.AddTodo("task one")
	second, _ := s.AddTodo("task two")

	todos := s.ListTodos()
	if len(todos) != 2 {
		t.Fatalf("expected 2 todos, got %d", len(todos))
	}

	if todos[0].ID != first.ID || todos[1].ID != second.ID {
		t.Fatalf("todos not returned in insertion order")
	}

	todos[0].Title = "mutated"
	if s.ListTodos()[0].Title == "mutated" {
		t.Fatalf("expected store to protect internal slice")
	}
}
