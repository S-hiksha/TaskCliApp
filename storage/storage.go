package storage

import (
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "path/filepath"

    "github.com/S-hiksha/task-cli/task"
)

// Storage interface — both implementations must have these methods
type Storage interface {
    Save(tasks []task.Task) error
    Load() ([]task.Task, error)
}

// ============ JSONStore ============
type JSONStore struct {
    filePath string
}

// NewJSONStore creates a JSONStore that saves to ~/.task-cli/tasks.json
func NewJSONStore() (*JSONStore, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return nil, fmt.Errorf("get home dir: %w", err)
    }

    dir := filepath.Join(home, ".task-cli")
    if err := os.MkdirAll(dir, 0755); err != nil {
        return nil, fmt.Errorf("create dir: %w", err)
    }

    return &JSONStore{
        filePath: filepath.Join(dir, "tasks.json"),
    }, nil
}

// Save writes tasks to JSON file
func (j *JSONStore) Save(tasks []task.Task) error {
    data, err := json.MarshalIndent(tasks, "", "  ")
    if err != nil {
        return fmt.Errorf("marshal: %w", err)
    }
    return os.WriteFile(j.filePath, data, 0644)
}

// Load reads tasks from JSON file
func (j *JSONStore) Load() ([]task.Task, error) {
    data, err := os.ReadFile(j.filePath)
    if errors.Is(err, os.ErrNotExist) {
        return []task.Task{}, nil  // no file yet — start empty
    }
    if err != nil {
        return nil, fmt.Errorf("read file: %w", err)
    }

    var tasks []task.Task
    if err := json.Unmarshal(data, &tasks); err != nil {
        return nil, fmt.Errorf("unmarshal: %w", err)
    }
    return tasks, nil
}

// ============ InMemoryStore ============
type InMemoryStore struct {
    tasks []task.Task
}

// NewInMemoryStore creates an empty in-memory store
func NewInMemoryStore() *InMemoryStore {
    return &InMemoryStore{tasks: []task.Task{}}
}

// Save stores tasks in memory
func (m *InMemoryStore) Save(tasks []task.Task) error {
    m.tasks = tasks
    return nil
}

// Load retrieves tasks from memory
func (m *InMemoryStore) Load() ([]task.Task, error) {
    return m.tasks, nil
}