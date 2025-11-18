package todo

import (
	"errors"
)

type Service struct {
	todoStore store
}

func NewService(s store) *Service {
	return &Service{
		todoStore: s,
	}
}

func (s *Service) ListTodos() ([]Todo, error) {
	return s.todoStore.ListTodos()
}

func (s *Service) GetTodo(id string) (Todo, error) {
	return s.todoStore.GetTodo(id)
}

func (s *Service) CreateTodo(t string) (Todo, error) {
	if t == "" {
		return Todo{}, errors.New("text cannot be empty")
	}
	return s.todoStore.CreateTodo(t)
}

func (s *Service) ToggleDone(id string) (Todo, error) {
	return s.todoStore.UpdateTodo(id, func(t Todo) Todo {
		t.Done = !t.Done
		return t
	})
}

func (s *Service) UpdateTodoText(id string, text string) (Todo, error) {
	return s.todoStore.UpdateTodo(id, func(t Todo) Todo {
		t.Text = text
		return t
	})
}

func (s *Service) DeleteTodo(id string) error {
	return s.todoStore.DeleteTodo(id)
}
