// Package task define o modelo de domínio e o armazenamento de tarefas.
package task

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrNotFound é retornado quando a tarefa não existe.
var ErrNotFound = errors.New("tarefa não encontrada")

// ErrInvalidTitle é retornado quando o título está vazio.
var ErrInvalidTitle = errors.New("o título é obrigatório")

// Task representa uma tarefa.
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Store é um repositório em memória, seguro para uso concorrente.
type Store struct {
	mu     sync.RWMutex
	tasks  map[int64]Task
	nextID int64
	now    func() time.Time
}

// NewStore cria um Store vazio.
func NewStore() *Store {
	return &Store{tasks: make(map[int64]Task), nextID: 1, now: time.Now}
}

// List retorna todas as tarefas ordenadas por ID.
func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Get busca uma tarefa pelo ID.
func (s *Store) Get(id int64) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

// Create adiciona uma nova tarefa.
func (s *Store) Create(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrInvalidTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now().UTC()
	t := Task{ID: s.nextID, Title: title, CreatedAt: now, UpdatedAt: now}
	s.tasks[t.ID] = t
	s.nextID++
	return t, nil
}

// Update altera título e/ou status. Campos nil são mantidos.
func (s *Store) Update(id int64, title *string, done *bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	if title != nil {
		trimmed := strings.TrimSpace(*title)
		if trimmed == "" {
			return Task{}, ErrInvalidTitle
		}
		t.Title = trimmed
	}
	if done != nil {
		t.Done = *done
	}
	t.UpdatedAt = s.now().UTC()
	s.tasks[id] = t
	return t, nil
}

// Delete remove uma tarefa.
func (s *Store) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}
