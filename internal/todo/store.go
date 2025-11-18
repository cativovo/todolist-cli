package todo

type store interface {
	ListTodos() ([]Todo, error)
	GetTodo(id string) (Todo, error)
	CreateTodo(t string) (Todo, error)
	UpdateTodo(id string, f func(t Todo) Todo) (Todo, error)
	DeleteTodo(id string) error
}
