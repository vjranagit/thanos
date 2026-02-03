package state

import (
	"os"
	"testing"
	"time"
)

func TestNewStore(t *testing.T) {
	tmpDB := "/tmp/test_thanos_state.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	// Verify tables exist
	var count int
	err = store.db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&count)
	if err != nil {
		t.Fatalf("Query tables failed: %v", err)
	}
	if count < 2 {
		t.Errorf("Expected at least 2 tables, got %d", count)
	}
}

func TestRecordDeployment(t *testing.T) {
	tmpDB := "/tmp/test_thanos_record.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	record := &DeploymentRecord{
		Timestamp:        time.Now(),
		ConfigHash:       "abc123",
		ConfigData:       `{"test": "data"}`,
		Status:           "success",
		Message:          "Test deployment",
		User:             "testuser",
		ResourcesCreated: 5,
		ResourcesUpdated: 2,
		ResourcesDeleted: 1,
	}

	id, err := store.RecordDeployment(record)
	if err != nil {
		t.Fatalf("RecordDeployment failed: %v", err)
	}

	if id == 0 {
		t.Error("Expected non-zero deployment ID")
	}

	// Verify record was stored
	retrieved, err := store.GetDeployment(id)
	if err != nil {
		t.Fatalf("GetDeployment failed: %v", err)
	}

	if retrieved.ConfigHash != record.ConfigHash {
		t.Errorf("ConfigHash mismatch: got %s, want %s", retrieved.ConfigHash, record.ConfigHash)
	}
	if retrieved.ResourcesCreated != record.ResourcesCreated {
		t.Errorf("ResourcesCreated mismatch: got %d, want %d", retrieved.ResourcesCreated, record.ResourcesCreated)
	}
}

func TestGetCurrentDeployment(t *testing.T) {
	tmpDB := "/tmp/test_thanos_current.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	// Initially no current deployment
	current, err := store.GetCurrentDeployment()
	if err != nil {
		t.Fatalf("GetCurrentDeployment failed: %v", err)
	}
	if current != nil {
		t.Error("Expected no current deployment initially")
	}

	// Record a deployment
	record := &DeploymentRecord{
		Timestamp:  time.Now(),
		ConfigHash: "def456",
		ConfigData: `{"test": "current"}`,
		Status:     "success",
		Message:    "Current deployment",
		User:       "testuser",
	}

	id, err := store.RecordDeployment(record)
	if err != nil {
		t.Fatalf("RecordDeployment failed: %v", err)
	}

	// Now current deployment should exist
	current, err = store.GetCurrentDeployment()
	if err != nil {
		t.Fatalf("GetCurrentDeployment failed: %v", err)
	}
	if current == nil {
		t.Fatal("Expected current deployment")
	}
	if current.ID != id {
		t.Errorf("Current deployment ID mismatch: got %d, want %d", current.ID, id)
	}
}

func TestListDeployments(t *testing.T) {
	tmpDB := "/tmp/test_thanos_list.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	// Record multiple deployments
	for i := 0; i < 5; i++ {
		record := &DeploymentRecord{
			Timestamp:  time.Now().Add(time.Duration(i) * time.Second),
			ConfigHash: "hash" + string(rune('0'+i)),
			ConfigData: `{"test": "data"}`,
			Status:     "success",
			User:       "testuser",
		}
		_, err := store.RecordDeployment(record)
		if err != nil {
			t.Fatalf("RecordDeployment failed: %v", err)
		}
		time.Sleep(10 * time.Millisecond) // Ensure different timestamps
	}

	// List deployments
	records, err := store.ListDeployments(10)
	if err != nil {
		t.Fatalf("ListDeployments failed: %v", err)
	}

	if len(records) != 5 {
		t.Errorf("Expected 5 deployments, got %d", len(records))
	}

	// Should be in reverse chronological order
	for i := 0; i < len(records)-1; i++ {
		if records[i].Timestamp.Before(records[i+1].Timestamp) {
			t.Error("Deployments not in reverse chronological order")
		}
	}
}

func TestRollback(t *testing.T) {
	tmpDB := "/tmp/test_thanos_rollback.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	// Record initial deployment
	record1 := &DeploymentRecord{
		Timestamp:  time.Now(),
		ConfigHash: "v1",
		ConfigData: `{"version": 1}`,
		Status:     "success",
		User:       "testuser",
	}
	id1, err := store.RecordDeployment(record1)
	if err != nil {
		t.Fatalf("RecordDeployment failed: %v", err)
	}

	// Record second deployment
	time.Sleep(10 * time.Millisecond)
	record2 := &DeploymentRecord{
		Timestamp:  time.Now(),
		ConfigHash: "v2",
		ConfigData: `{"version": 2}`,
		Status:     "success",
		User:       "testuser",
	}
	_, err = store.RecordDeployment(record2)
	if err != nil {
		t.Fatalf("RecordDeployment failed: %v", err)
	}

	// Rollback to first deployment
	err = store.Rollback(id1)
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Verify current deployment is now id1
	current, err := store.GetCurrentDeployment()
	if err != nil {
		t.Fatalf("GetCurrentDeployment failed: %v", err)
	}
	if current.ConfigHash != "v1" {
		t.Errorf("Expected config hash 'v1' after rollback, got %s", current.ConfigHash)
	}
}

func TestDetectDrift(t *testing.T) {
	tmpDB := "/tmp/test_thanos_drift.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	// No deployment yet - should detect drift
	drift, err := store.DetectDrift("somehash")
	if err != nil {
		t.Fatalf("DetectDrift failed: %v", err)
	}
	if !drift {
		t.Error("Expected drift when no deployment exists")
	}

	// Record deployment
	record := &DeploymentRecord{
		Timestamp:  time.Now(),
		ConfigHash: "current_hash",
		ConfigData: `{"test": "data"}`,
		Status:     "success",
		User:       "testuser",
	}
	_, err = store.RecordDeployment(record)
	if err != nil {
		t.Fatalf("RecordDeployment failed: %v", err)
	}

	// Same hash - no drift
	drift, err = store.DetectDrift("current_hash")
	if err != nil {
		t.Fatalf("DetectDrift failed: %v", err)
	}
	if drift {
		t.Error("Expected no drift with same hash")
	}

	// Different hash - drift detected
	drift, err = store.DetectDrift("different_hash")
	if err != nil {
		t.Fatalf("DetectDrift failed: %v", err)
	}
	if !drift {
		t.Error("Expected drift with different hash")
	}
}

func TestGetStats(t *testing.T) {
	tmpDB := "/tmp/test_thanos_stats.db"
	defer os.Remove(tmpDB)

	store, err := NewStore(tmpDB)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	defer store.Close()

	// Record various deployments
	deployments := []struct {
		status string
	}{
		{"success"},
		{"success"},
		{"failed"},
		{"rollback"},
	}

	for _, d := range deployments {
		record := &DeploymentRecord{
			Timestamp:  time.Now(),
			ConfigHash: "test",
			ConfigData: `{}`,
			Status:     d.status,
			User:       "testuser",
		}
		_, err := store.RecordDeployment(record)
		if err != nil {
			t.Fatalf("RecordDeployment failed: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Get stats
	stats, err := store.GetStats()
	if err != nil {
		t.Fatalf("GetStats failed: %v", err)
	}

	if stats["total_deployments"] != 4 {
		t.Errorf("Expected 4 total deployments, got %v", stats["total_deployments"])
	}
	if stats["successful_deployments"] != 2 {
		t.Errorf("Expected 2 successful deployments, got %v", stats["successful_deployments"])
	}
	if stats["failed_deployments"] != 1 {
		t.Errorf("Expected 1 failed deployment, got %v", stats["failed_deployments"])
	}
	if stats["rollbacks"] != 1 {
		t.Errorf("Expected 1 rollback, got %v", stats["rollbacks"])
	}
}
