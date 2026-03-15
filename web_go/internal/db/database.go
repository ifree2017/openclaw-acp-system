package db

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS workflows (
			id TEXT PRIMARY KEY,
			requirement TEXT NOT NULL,
			status TEXT DEFAULT 'pending',
			gitea_repo TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS stages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			workflow_id TEXT NOT NULL,
			name TEXT NOT NULL,
			status TEXT DEFAULT 'pending',
			content TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (workflow_id) REFERENCES workflows(id)
		);
	`)

	return err
}

type Workflow struct {
	ID          string    `json:"id"`
	Requirement string    `json:"requirement"`
	Status      string    `json:"status"`
	GiteaRepo   string    `json:"gitea_repo,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Stage struct {
	ID         int       `json:"id"`
	WorkflowID string    `json:"workflow_id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	Content    string    `json:"content,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func CreateWorkflow(w *Workflow) error {
	_, err := DB.Exec(
		"INSERT INTO workflows (id, requirement, status) VALUES (?, ?, ?)",
		w.ID, w.Requirement, w.Status,
	)
	return err
}

func GetWorkflow(id string) (*Workflow, error) {
	var w Workflow
	err := DB.QueryRow(
		"SELECT id, requirement, status, gitea_repo, created_at, updated_at FROM workflows WHERE id = ?",
		id,
	).Scan(&w.ID, &w.Requirement, &w.Status, &w.GiteaRepo, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func UpdateWorkflowStatus(id, status string) error {
	_, err := DB.Exec(
		"UPDATE workflows SET status = ?, updated_at = ? WHERE id = ?",
		status, time.Now(), id,
	)
	return err
}

func UpdateWorkflowGiteaRepo(id, repo string) error {
	_, err := DB.Exec(
		"UPDATE workflows SET gitea_repo = ?, updated_at = ? WHERE id = ?",
		repo, time.Now(), id,
	)
	return err
}

func GetAllWorkflows() ([]Workflow, error) {
	rows, err := DB.Query("SELECT id, requirement, status, gitea_repo, created_at, updated_at FROM workflows ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workflows []Workflow
	for rows.Next() {
		var w Workflow
		if err := rows.Scan(&w.ID, &w.Requirement, &w.Status, &w.GiteaRepo, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		workflows = append(workflows, w)
	}
	return workflows, nil
}

func CreateStage(s *Stage) error {
	_, err := DB.Exec(
		"INSERT INTO stages (workflow_id, name, status) VALUES (?, ?, ?)",
		s.WorkflowID, s.Name, s.Status,
	)
	return err
}

func UpdateStageStatus(workflowID, name, status string) error {
	_, err := DB.Exec(
		"UPDATE stages SET status = ?, updated_at = ? WHERE workflow_id = ? AND name = ?",
		status, time.Now(), workflowID, name,
	)
	return err
}

func GetStages(workflowID string) ([]Stage, error) {
	rows, err := DB.Query(
		"SELECT id, workflow_id, name, status, created_at, updated_at FROM stages WHERE workflow_id = ? ORDER BY id",
		workflowID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stages []Stage
	for rows.Next() {
		var s Stage
		if err := rows.Scan(&s.ID, &s.WorkflowID, &s.Name, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		stages = append(stages, s)
	}
	return stages, nil
}
