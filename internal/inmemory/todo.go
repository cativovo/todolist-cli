package inmemory

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/cativovo/todolist-cli/internal/todo"
)

type TodoStore struct {
	id      int
	todoMap map[string]todo.Todo
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todoMap: make(map[string]todo.Todo),
	}
}

func (ts *TodoStore) ListTodos() ([]todo.Todo, error) {
	r := make([]todo.Todo, 0, len(ts.todoMap))
	for _, v := range ts.todoMap {
		r = append(r, v)
	}
	slices.SortFunc(r, func(a, b todo.Todo) int {
		if a.Done != b.Done {
			if a.Done {
				return 1
			}
			return -1
		}
		return b.UpdatedAt.Compare(a.UpdatedAt)
	})
	return r, nil
}

func (ts *TodoStore) GetTodo(id string) (todo.Todo, error) {
	v, ok := ts.todoMap[id]
	if !ok {
		return todo.Todo{}, errors.New("todo not found")
	}
	return v, nil
}

func (ts *TodoStore) CreateTodo(text string) (todo.Todo, error) {
	now := time.Now()
	id := strconv.Itoa(ts.id)
	t := todo.Todo{
		ID:        id,
		Text:      text,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	ts.todoMap[id] = t
	ts.id++
	return t, nil
}

func (ts *TodoStore) UpdateTodo(id string, f func(todo.Todo) todo.Todo) (todo.Todo, error) {
	v, ok := ts.todoMap[id]
	if !ok {
		return todo.Todo{}, errors.New("todo not found")
	}

	t := f(v)
	t.UpdatedAt = time.Now()
	ts.todoMap[id] = t
	return t, nil
}

func (ts *TodoStore) DeleteTodo(id string) error {
	delete(ts.todoMap, id)
	return nil
}
