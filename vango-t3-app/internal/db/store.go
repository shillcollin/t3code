package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pingdotgg/t3code-vango/internal/domain"
)

var (
	SharedStore *Store
	initOnce    sync.Once
	initErr     error
)

type Store struct {
	db *sql.DB
	mu sync.RWMutex
}

// GetSharedStore returns a singleton instance of the database store
func GetSharedStore() (*Store, error) {
	initOnce.Do(func() {
		store, err := NewStore("./db/vango-t3.db")
		if err != nil {
			initErr = err
			return
		}
		SharedStore = store
	})
	return SharedStore, initErr
}

// NewStore initializes a new SQLite database store
func NewStore(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	store := &Store{db: db}
	if err := store.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	// Insert default project and thread if empty
	store.seedDefaults()

	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS projects (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		workspace_root TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		deleted_at TEXT
	);

	CREATE TABLE IF NOT EXISTS threads (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		title TEXT NOT NULL,
		model_selection TEXT NOT NULL,
		runtime_mode TEXT NOT NULL,
		interaction_mode TEXT NOT NULL,
		branch TEXT,
		worktree_path TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		archived_at TEXT,
		deleted_at TEXT,
		FOREIGN KEY(project_id) REFERENCES projects(id)
	);

	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		thread_id TEXT NOT NULL,
		role TEXT NOT NULL,
		text TEXT NOT NULL,
		turn_id TEXT,
		streaming BOOLEAN NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		FOREIGN KEY(thread_id) REFERENCES threads(id)
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) seedDefaults() {
	var count int
	s.db.QueryRow("SELECT COUNT(*) FROM projects").Scan(&count)
	if count == 0 {
		now := time.Now().UTC().Format(time.RFC3339)
		s.db.Exec(`INSERT INTO projects (id, title, workspace_root, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			"proj_default", "Default Project", "/workspace", now, now)
		s.db.Exec(`INSERT INTO threads (id, project_id, title, model_selection, runtime_mode, interaction_mode, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			"thread_default", "proj_default", "New Chat", "claude-3-7-sonnet", "default", "chat", now, now)
	}
}

// GetSnapshot retrieves the entire snapshot for the UI
func (s *Store) GetSnapshot() (*domain.OrchestrationReadModel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	projects, err := s.getProjects()
	if err != nil {
		return nil, err
	}

	threads, err := s.getThreads()
	if err != nil {
		return nil, err
	}

	return &domain.OrchestrationReadModel{
		SnapshotSequence: 1,
		Projects:         projects,
		Threads:          threads,
		UpdatedAt:        time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *Store) getProjects() ([]domain.OrchestrationProject, error) {
	rows, err := s.db.Query("SELECT id, title, workspace_root, created_at, updated_at, deleted_at FROM projects")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []domain.OrchestrationProject
	for rows.Next() {
		var p domain.OrchestrationProject
		var deletedAt sql.NullString
		if err := rows.Scan(&p.ID, &p.Title, &p.WorkspaceRoot, &p.CreatedAt, &p.UpdatedAt, &deletedAt); err != nil {
			return nil, err
		}
		if deletedAt.Valid {
			p.DeletedAt = &deletedAt.String
		}
		// TODO: load scripts
		p.Scripts = []domain.ProjectScript{}
		projects = append(projects, p)
	}
	return projects, nil
}

func (s *Store) getThreads() ([]domain.OrchestrationThread, error) {
	rows, err := s.db.Query("SELECT id, project_id, title, model_selection, runtime_mode, interaction_mode, branch, worktree_path, created_at, updated_at, archived_at, deleted_at FROM threads")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var threads []domain.OrchestrationThread
	for rows.Next() {
		var t domain.OrchestrationThread
		var branch, worktreePath, archivedAt, deletedAt sql.NullString
		if err := rows.Scan(
			&t.ID, &t.ProjectID, &t.Title, &t.ModelSelection, &t.RuntimeMode, &t.InteractionMode,
			&branch, &worktreePath, &t.CreatedAt, &t.UpdatedAt, &archivedAt, &deletedAt,
		); err != nil {
			return nil, err
		}
		if branch.Valid {
			t.Branch = &branch.String
		}
		if worktreePath.Valid {
			t.WorktreePath = &worktreePath.String
		}
		if archivedAt.Valid {
			t.ArchivedAt = &archivedAt.String
		}
		if deletedAt.Valid {
			t.DeletedAt = &deletedAt.String
		}

		msgs, err := s.getMessagesByThreadLocked(t.ID)
		if err != nil {
			return nil, err
		}
		t.Messages = msgs
		threads = append(threads, t)
	}
	return threads, nil
}

func (s *Store) GetThread(id domain.ThreadId) (*domain.OrchestrationThread, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var t domain.OrchestrationThread
	var branch, worktreePath, archivedAt, deletedAt sql.NullString

	err := s.db.QueryRow("SELECT id, project_id, title, model_selection, runtime_mode, interaction_mode, branch, worktree_path, created_at, updated_at, archived_at, deleted_at FROM threads WHERE id = ?", string(id)).
		Scan(&t.ID, &t.ProjectID, &t.Title, &t.ModelSelection, &t.RuntimeMode, &t.InteractionMode, &branch, &worktreePath, &t.CreatedAt, &t.UpdatedAt, &archivedAt, &deletedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("thread not found: %s", id)
		}
		return nil, err
	}

	if branch.Valid {
		t.Branch = &branch.String
	}
	if worktreePath.Valid {
		t.WorktreePath = &worktreePath.String
	}
	if archivedAt.Valid {
		t.ArchivedAt = &archivedAt.String
	}
	if deletedAt.Valid {
		t.DeletedAt = &deletedAt.String
	}

	msgs, err := s.getMessagesByThreadLocked(t.ID)
	if err != nil {
		return nil, err
	}
	t.Messages = msgs

	return &t, nil
}

func (s *Store) CreateThread(t domain.OrchestrationThread) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	if t.CreatedAt == "" {
		t.CreatedAt = now
	}
	if t.UpdatedAt == "" {
		t.UpdatedAt = now
	}

	_, err := s.db.Exec(`INSERT INTO threads (id, project_id, title, model_selection, runtime_mode, interaction_mode, branch, worktree_path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(t.ID), string(t.ProjectID), t.Title, string(t.ModelSelection), string(t.RuntimeMode), string(t.InteractionMode), t.Branch, t.WorktreePath, t.CreatedAt, t.UpdatedAt)
	return err
}

func (s *Store) GetMessagesByThread(threadId domain.ThreadId) ([]domain.OrchestrationMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.getMessagesByThreadLocked(threadId)
}

func (s *Store) getMessagesByThreadLocked(threadId domain.ThreadId) ([]domain.OrchestrationMessage, error) {
	rows, err := s.db.Query("SELECT id, role, text, turn_id, streaming, created_at, updated_at FROM messages WHERE thread_id = ? ORDER BY created_at ASC", string(threadId))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.OrchestrationMessage
	for rows.Next() {
		var m domain.OrchestrationMessage
		var turnId sql.NullString
		if err := rows.Scan(&m.ID, &m.Role, &m.Text, &turnId, &m.Streaming, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		if turnId.Valid {
			tid := domain.TurnId(turnId.String)
			m.TurnId = &tid
		}
		messages = append(messages, m)
	}
	return messages, nil
}

func (s *Store) CreateMessage(m domain.OrchestrationMessage, threadId domain.ThreadId) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	if m.CreatedAt == "" {
		m.CreatedAt = now
	}
	if m.UpdatedAt == "" {
		m.UpdatedAt = now
	}

	var turnId *string
	if m.TurnId != nil {
		tid := string(*m.TurnId)
		turnId = &tid
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT INTO messages (id, thread_id, role, text, turn_id, streaming, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		string(m.ID), string(threadId), string(m.Role), m.Text, turnId, m.Streaming, m.CreatedAt, m.UpdatedAt)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`UPDATE threads SET updated_at = ? WHERE id = ?`, now, string(threadId))
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Ensure the db directory exists before we try to open a file in it
func init() {
    // This is handled via standard directories setup elsewhere if needed,
	// but let's make sure it's valid for now.
}
