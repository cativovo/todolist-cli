package tui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
	"github.com/cativovo/todolist-cli/internal/todo"
)

var baseStyle = lipgloss.NewStyle()

var (
	dimColor        = lipgloss.Color("250")
	hightlightColor = lipgloss.Color("#EE6FF8")
)

type fetchTodosMsg struct{}

type removeNotificationMsg struct {
	id int
}

type notification struct {
	id  int
	msg string
}

type model struct {
	todosService *todo.Service
	todos        []todo.Todo

	// dialogs
	createTodoDialogVisible bool
	updateTodoDialogVisible bool
	deleteTodoDialogVisible bool
	helpDialogVisible       bool

	// inputs
	createTodoInput textinput.Model
	updateTodoInput textinput.Model

	// notifications
	notifications  []notification
	notificationID int

	cursor int
	height int
	width  int
}

func New(ts *todo.Service) model {
	cti := textinput.New()
	cti.Prompt = ""
	return model{
		createTodoInput: cti,
		updateTodoInput: cti,
		todosService:    ts,
	}
}

func (model) Init() tea.Cmd {
	return func() tea.Msg {
		return fetchTodosMsg{}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.closeAllDialogs()
		case "down":
			m.moveCursorDown()
		case "up":
			m.moveCursorUp()
		case "space":
			if !m.createTodoDialogVisible && !m.updateTodoDialogVisible && !m.deleteTodoDialogVisible {
				return m.toggleDone()
			}
		case "delete":
			m.toggleDeleteTodoDialog()
		case "y":
			if m.deleteTodoDialogVisible {
				return m.deleteTodo()
			}
		case "n":
			if m.deleteTodoDialogVisible {
				m.toggleDeleteTodoDialog()
			}
		case "enter":
			if m.createTodoDialogVisible {
				return m.createTodo()
			}
			if m.updateTodoDialogVisible {
				return m.updateTodo()
			}
		case "ctrl+n":
			m.toggleCreateTodoDialog()
		case "ctrl+e":
			m.toggleUpdateTodoDialog()
		case "?":
			m.toggleHelpDialog()
		}
	case fetchTodosMsg:
		m.fetchTodos()
	case removeNotificationMsg:
		return m.removeError(msg.id), nil
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
	}

	var cmds []tea.Cmd
	var cmd tea.Cmd
	m.createTodoInput, cmd = m.createTodoInput.Update(msg)
	cmds = append(cmds, cmd)
	m.updateTodoInput, cmd = m.updateTodoInput.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	const header = "Todos:\n\n"
	const footer = "\n\nPress ? to show help."
	s := header + m.renderTodos() + footer

	canvas := lipgloss.NewCanvas(
		lipgloss.NewLayer(s),
	)

	if m.createTodoDialogVisible {
		c := lipgloss.JoinVertical(
			lipgloss.Top,
			dialogTitleStyle.Render("Create Todo"),
			inputStyle.Render(m.createTodoInput.View()),
		)
		canvas.AddLayers(m.renderDialog(c))
	}

	if m.updateTodoDialogVisible {
		c := lipgloss.JoinVertical(
			lipgloss.Top,
			dialogTitleStyle.Render("Update Todo"),
			inputStyle.Render(m.updateTodoInput.View()),
		)
		canvas.AddLayers(m.renderDialog(c))
	}

	if m.deleteTodoDialogVisible {
		c := lipgloss.JoinVertical(
			lipgloss.Top,
			dialogTitleStyle.Render("Delete Todo?"),
			lipgloss.NewStyle().Width(58).Align(lipgloss.Center).Render("Y/N"),
		)
		canvas.AddLayers(m.renderDialog(c))
	}

	if m.helpDialogVisible {
		canvas.AddLayers(m.renderHelp())
	}

	canvas.AddLayers(m.renderNotifications()...)

	var v tea.View
	v.SetContent(canvas.Render())
	v.AltScreen = true
	return v
}

func (m *model) fetchTodos() {
	var err error
	m.todos, err = m.todosService.ListTodos()
	_ = err
}

func (m model) renderDialog(c string) *lipgloss.Layer {
	x := (m.width - dialogStyle.GetWidth()) / 2
	y := (m.height - dialogStyle.GetHeight() - lipgloss.Height(c)) / 2
	return lipgloss.NewLayer(dialogStyle.Render(c)).X(x).Y(y)
}

func (m model) renderHelp() *lipgloss.Layer {
	c := `
	ctrl+c - quit
	ctrl+n - create todo
	ctrl+e - update todo
	delete - delete todo
	space - toggle done
	`
	return m.renderDialog(c)
}

func (m model) renderNotifications() []*lipgloss.Layer {
	x := m.width - notificationStyle.GetWidth()
	l := len(m.notifications)
	r := make([]*lipgloss.Layer, 0, l)
	for i, v := range m.notifications {
		n := notificationStyle.Render(v.msg)
		o := l - 1 - i
		r = append(r, lipgloss.NewLayer(n).X(x).Y(lipgloss.Height(n)*o))
	}
	return r
}

func (m model) renderTodos() string {
	if len(m.todos) == 0 {
		return "Press ctrl+n to create a todo."
	}

	l := list.
		New().
		Enumerator(func(_ list.Items, i int) string {
			var b strings.Builder

			if m.cursor == i {
				b.WriteRune('>')
			} else {
				b.WriteRune(' ')
			}

			t := m.todos[i]
			if t.Done {
				b.WriteString(" [x] ")
			} else {
				b.WriteString(" [ ] ")
			}

			return b.String()
		}).
		ItemStyleFunc(func(_ list.Items, i int) lipgloss.Style {
			st := baseStyle
			if t := m.todos[i]; t.Done {
				st = st.Strikethrough(true).Foreground(dimColor)
			}
			if m.cursor == i {
				return st.Foreground(hightlightColor).Underline(true)
			}
			return st
		}).
		EnumeratorStyleFunc(func(_ list.Items, i int) lipgloss.Style {
			if m.cursor == i {
				return lipgloss.NewStyle().Foreground(hightlightColor)
			}
			return lipgloss.NewStyle().Foreground(dimColor)
		})

	for _, v := range m.todos {
		l.Item(v.Text)
	}

	return l.String()
}

func (m *model) moveCursorUp() {
	m.cursor--
	if m.cursor <= -1 {
		m.cursor = len(m.todos) - 1
	}
}

func (m *model) moveCursorDown() {
	m.cursor++
	if m.cursor > len(m.todos)-1 {
		m.cursor = 0
	}
}

func (m *model) toggleCreateTodoDialog() {
	if m.updateTodoDialogVisible || m.deleteTodoDialogVisible || m.helpDialogVisible {
		return
	}

	m.createTodoDialogVisible = !m.createTodoDialogVisible
	if m.createTodoDialogVisible {
		m.createTodoInput.Focus()
	} else {
		m.createTodoInput.Blur()
	}
}

func (m *model) toggleUpdateTodoDialog() {
	c := m.createTodoDialogVisible ||
		m.deleteTodoDialogVisible ||
		m.helpDialogVisible ||
		len(m.todos) == 0
	if c {
		return
	}

	m.updateTodoDialogVisible = !m.updateTodoDialogVisible
	if m.updateTodoDialogVisible {
		m.updateTodoInput.Focus()
	} else {
		m.updateTodoInput.Blur()
	}
	m.updateTodoInput.SetValue(m.todos[m.cursor].Text)
}

func (m *model) toggleHelpDialog() {
	c := m.createTodoDialogVisible ||
		m.updateTodoDialogVisible ||
		m.deleteTodoDialogVisible
	if c {
		return
	}
	m.helpDialogVisible = !m.helpDialogVisible
}

func (m *model) toggleDeleteTodoDialog() {
	c := m.createTodoDialogVisible ||
		m.updateTodoDialogVisible ||
		len(m.todos) == 0
	if c {
		return
	}
	m.deleteTodoDialogVisible = !m.deleteTodoDialogVisible
}

func (m model) createTodo() (tea.Model, tea.Cmd) {
	_, err := m.todosService.CreateTodo(m.createTodoInput.Value())
	if err != nil {
		return m.addError(err.Error())
	}

	m.createTodoInput.SetValue("")
	m.toggleCreateTodoDialog()
	return m, func() tea.Msg {
		return fetchTodosMsg{}
	}
}

func (m model) updateTodo() (tea.Model, tea.Cmd) {
	_, err := m.todosService.UpdateTodoText(m.todos[m.cursor].ID, m.updateTodoInput.Value())
	if err != nil {
		return m.addError(err.Error())
	}
	m.updateTodoInput.SetValue("")
	m.toggleUpdateTodoDialog()
	return m, func() tea.Msg {
		return fetchTodosMsg{}
	}
}

func (m model) deleteTodo() (tea.Model, tea.Cmd) {
	err := m.todosService.DeleteTodo(m.todos[m.cursor].ID)
	if err != nil {
		return m.addError(err.Error())
	}
	m.toggleDeleteTodoDialog()
	return m, func() tea.Msg {
		return fetchTodosMsg{}
	}
}

func (m model) toggleDone() (tea.Model, tea.Cmd) {
	_, err := m.todosService.ToggleDone(m.todos[m.cursor].ID)
	if err != nil {
		return m.addError(err.Error())
	}
	return m, func() tea.Msg {
		return fetchTodosMsg{}
	}
}

func (m *model) closeAllDialogs() {
	m.createTodoInput.SetValue("")
	m.createTodoDialogVisible = false

	m.updateTodoInput.SetValue("")
	m.updateTodoDialogVisible = false

	m.deleteTodoDialogVisible = false

	m.helpDialogVisible = false
}

func (m model) addError(msg string) (tea.Model, tea.Cmd) {
	id := m.notificationID
	m.notifications = append(m.notifications, notification{id: id, msg: msg})
	m.notificationID++

	return m, func() tea.Msg {
		time.Sleep(time.Second * 3)
		return removeNotificationMsg{id: id}
	}
}

func (m model) removeError(id int) tea.Model {
	r := make([]notification, 0, len(m.notifications)-1)
	for _, v := range m.notifications {
		if v.id == id {
			continue
		}
		r = append(r, v)
	}
	m.notifications = r
	return m
}
