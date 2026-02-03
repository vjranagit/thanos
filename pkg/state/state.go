package state

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Store manages deployment state and history
type Store struct {
	db *sql.DB
}

// DeploymentRecord represents a deployment in history
type DeploymentRecord struct {
	ID          int64
	Timestamp   time.Time
	ConfigHash  string
	ConfigData  string
	Status      string
	Message     string
	User        string
	ResourcesCreated int
	ResourcesUpdated int
	ResourcesDeleted int
}

// NewStore creates a new state store
func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	store := &Store{db: db}
	if err := store.initialize(); err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	return store, nil
}

// Close closes the database connection
func (s *Store) Close() error {
	return s.db.Close()
}

// initialize creates the database schema
func (s *Store) initialize() error {
	schema := `
	CREATE TABLE IF NOT EXISTS deployments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME NOT NULL,
		config_hash TEXT NOT NULL,
		config_data TEXT NOT NULL,
		status TEXT NOT NULL,
		message TEXT,
		user TEXT,
		resources_created INTEGER DEFAULT 0,
		resources_updated INTEGER DEFAULT 0,
		resources_deleted INTEGER DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_deployments_timestamp ON deployments(timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_deployments_hash ON deployments(config_hash);

	CREATE TABLE IF NOT EXISTS current_state (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		deployment_id INTEGER NOT NULL,
		last_updated DATETIME NOT NULL,
		FOREIGN KEY (deployment_id) REFERENCES deployments(id)
	);
	`

	_, err := s.db.Exec(schema)
	return err
}

// RecordDeployment records a new deployment
func (s *Store) RecordDeployment(record *DeploymentRecord) (int64, error) {
	query := `
		INSERT INTO deployments (timestamp, config_hash, config_data, status, message, user, resources_created, resources_updated, resources_deleted)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.Exec(query,
		record.Timestamp,
		record.ConfigHash,
		record.ConfigData,
		record.Status,
		record.Message,
		record.User,
		record.ResourcesCreated,
		record.ResourcesUpdated,
		record.ResourcesDeleted,
	)
	if err != nil {
		return 0, fmt.Errorf("insert deployment: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}

	// Update current state
	if record.Status == "success" {
		if err := s.updateCurrentState(id); err != nil {
			return id, fmt.Errorf("update current state: %w", err)
		}
	}

	return id, nil
}

// updateCurrentState updates the current deployment pointer
func (s *Store) updateCurrentState(deploymentID int64) error {
	query := `
		INSERT OR REPLACE INTO current_state (id, deployment_id, last_updated)
		VALUES (1, ?, ?)
	`
	_, err := s.db.Exec(query, deploymentID, time.Now())
	return err
}

// GetCurrentDeployment returns the current active deployment
func (s *Store) GetCurrentDeployment() (*DeploymentRecord, error) {
	query := `
		SELECT d.* FROM deployments d
		INNER JOIN current_state cs ON d.id = cs.deployment_id
		WHERE cs.id = 1
	`

	var record DeploymentRecord
	err := s.db.QueryRow(query).Scan(
		&record.ID,
		&record.Timestamp,
		&record.ConfigHash,
		&record.ConfigData,
		&record.Status,
		&record.Message,
		&record.User,
		&record.ResourcesCreated,
		&record.ResourcesUpdated,
		&record.ResourcesDeleted,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query current deployment: %w", err)
	}

	return &record, nil
}

// GetDeployment retrieves a deployment by ID
func (s *Store) GetDeployment(id int64) (*DeploymentRecord, error) {
	query := `
		SELECT * FROM deployments WHERE id = ?
	`

	var record DeploymentRecord
	err := s.db.QueryRow(query, id).Scan(
		&record.ID,
		&record.Timestamp,
		&record.ConfigHash,
		&record.ConfigData,
		&record.Status,
		&record.Message,
		&record.User,
		&record.ResourcesCreated,
		&record.ResourcesUpdated,
		&record.ResourcesDeleted,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("deployment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query deployment: %w", err)
	}

	return &record, nil
}

// ListDeployments returns deployment history
func (s *Store) ListDeployments(limit int) ([]DeploymentRecord, error) {
	query := `
		SELECT * FROM deployments
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("query deployments: %w", err)
	}
	defer rows.Close()

	var records []DeploymentRecord
	for rows.Next() {
		var record DeploymentRecord
		err := rows.Scan(
			&record.ID,
			&record.Timestamp,
			&record.ConfigHash,
			&record.ConfigData,
			&record.Status,
			&record.Message,
			&record.User,
			&record.ResourcesCreated,
			&record.ResourcesUpdated,
			&record.ResourcesDeleted,
		)
		if err != nil {
			return nil, fmt.Errorf("scan deployment: %w", err)
		}
		records = append(records, record)
	}

	return records, nil
}

// Rollback rolls back to a previous deployment
func (s *Store) Rollback(targetID int64) error {
	// Verify target deployment exists
	target, err := s.GetDeployment(targetID)
	if err != nil {
		return fmt.Errorf("get target deployment: %w", err)
	}

	if target.Status != "success" {
		return fmt.Errorf("cannot rollback to failed deployment")
	}

	// Update current state pointer
	if err := s.updateCurrentState(targetID); err != nil {
		return fmt.Errorf("update current state: %w", err)
	}

	// Record rollback action
	rollbackRecord := &DeploymentRecord{
		Timestamp:  time.Now(),
		ConfigHash: target.ConfigHash,
		ConfigData: target.ConfigData,
		Status:     "rollback",
		Message:    fmt.Sprintf("Rolled back to deployment #%d", targetID),
		User:       "system",
	}

	_, err = s.RecordDeployment(rollbackRecord)
	return err
}

// DetectDrift compares current state with desired configuration
func (s *Store) DetectDrift(desiredConfigHash string) (bool, error) {
	current, err := s.GetCurrentDeployment()
	if err != nil {
		return false, fmt.Errorf("get current deployment: %w", err)
	}

	if current == nil {
		return true, nil // No current deployment = drift
	}

	return current.ConfigHash != desiredConfigHash, nil
}

// PrintHistory prints deployment history in a formatted table
func (s *Store) PrintHistory(limit int) error {
	records, err := s.ListDeployments(limit)
	if err != nil {
		return err
	}

	if len(records) == 0 {
		fmt.Println("No deployment history found")
		return nil
	}

	fmt.Println("╔══════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                      DEPLOYMENT HISTORY                              ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════════════╝")
	fmt.Println()

	currentDeployment, _ := s.GetCurrentDeployment()
	currentID := int64(0)
	if currentDeployment != nil {
		currentID = currentDeployment.ID
	}

	fmt.Printf("%-5s %-20s %-10s %-8s %s\n", "ID", "TIMESTAMP", "STATUS", "CHANGES", "MESSAGE")
	fmt.Println("──────────────────────────────────────────────────────────────────────")

	for _, record := range records {
		current := ""
		if record.ID == currentID {
			current = " ← CURRENT"
		}

		changes := fmt.Sprintf("+%d ~%d -%d",
			record.ResourcesCreated,
			record.ResourcesUpdated,
			record.ResourcesDeleted,
		)

		statusSymbol := "✓"
		if record.Status == "failed" {
			statusSymbol = "✗"
		} else if record.Status == "rollback" {
			statusSymbol = "↺"
		}

		fmt.Printf("%-5d %-20s %s %-9s %-8s %s%s\n",
			record.ID,
			record.Timestamp.Format("2006-01-02 15:04:05"),
			statusSymbol,
			record.Status,
			changes,
			truncate(record.Message, 30),
			current,
		)
	}

	fmt.Println()
	return nil
}

// truncate truncates a string to specified length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// ExportState exports the current state as JSON
func (s *Store) ExportState() ([]byte, error) {
	records, err := s.ListDeployments(1000)
	if err != nil {
		return nil, err
	}

	return json.MarshalIndent(records, "", "  ")
}

// GetStats returns statistics about deployments
func (s *Store) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total deployments
	var total int
	err := s.db.QueryRow("SELECT COUNT(*) FROM deployments").Scan(&total)
	if err != nil {
		return nil, err
	}
	stats["total_deployments"] = total

	// Successful deployments
	var successful int
	err = s.db.QueryRow("SELECT COUNT(*) FROM deployments WHERE status = 'success'").Scan(&successful)
	if err != nil {
		return nil, err
	}
	stats["successful_deployments"] = successful

	// Failed deployments
	var failed int
	err = s.db.QueryRow("SELECT COUNT(*) FROM deployments WHERE status = 'failed'").Scan(&failed)
	if err != nil {
		return nil, err
	}
	stats["failed_deployments"] = failed

	// Rollbacks
	var rollbacks int
	err = s.db.QueryRow("SELECT COUNT(*) FROM deployments WHERE status = 'rollback'").Scan(&rollbacks)
	if err != nil {
		return nil, err
	}
	stats["rollbacks"] = rollbacks

	return stats, nil
}
