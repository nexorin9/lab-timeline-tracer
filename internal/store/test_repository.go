package store

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/parser"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	// Use temporary file for test database
	tmpFile, err := os.CreateTemp("", "test_db_*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()

	db, err := sql.Open("sqlite3", tmpFile.Name())
	if err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("Failed to open database: %v", err)
	}

	// Create schema
	schema := `
	CREATE TABLE IF NOT EXISTS scan_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		specimen_id TEXT NOT NULL,
		event_type TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		operator TEXT,
		location TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS timeline_nodes (
		id TEXT PRIMARY KEY,
		specimen_id TEXT NOT NULL,
		node_type TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		parent_node_id TEXT,
		data_json TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS anomalies (
		id TEXT PRIMARY KEY,
		specimen_id TEXT NOT NULL,
		anomaly_type TEXT NOT NULL,
		node_id TEXT,
		description TEXT,
		severity TEXT DEFAULT 'warning',
		detected_at DATETIME NOT NULL,
		resolved_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS departments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		contact TEXT,
		location TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS specimens (
		id TEXT PRIMARY KEY,
		patient_id TEXT NOT NULL,
		patient_name TEXT,
		test_type TEXT,
		application_time DATETIME,
		status TEXT DEFAULT 'pending',
		department_id INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (department_id) REFERENCES departments(id)
	);

	CREATE TABLE IF NOT EXISTS alerts (
		id TEXT PRIMARY KEY,
		anomaly_id TEXT NOT NULL,
		severity TEXT NOT NULL,
		message TEXT,
		acknowledged INTEGER DEFAULT 0,
		acknowledged_by TEXT,
		acknowledged_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (anomaly_id) REFERENCES anomalies(id)
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		os.Remove(tmpFile.Name())
		t.Fatalf("Failed to create schema: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.Remove(tmpFile.Name())
	}

	return db, cleanup
}

func TestScanEventRepo_Insert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewScanEventRepo(db)
	event := &parser.ScanEvent{
		SpecimenID: "SP001",
		EventType:  "sampling",
		Timestamp:  time.Now(),
		Operator:    "N001",
		Location:    "护士站A",
	}

	err := repo.Insert(event)
	if err != nil {
		t.Fatalf("Failed to insert scan event: %v", err)
	}

	events, err := repo.FindBySpecimenID("SP001")
	if err != nil {
		t.Fatalf("Failed to find scan events: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(events))
	}

	if events[0].SpecimenID != "SP001" {
		t.Errorf("Expected specimen ID SP001, got %s", events[0].SpecimenID)
	}

	if events[0].EventType != "sampling" {
		t.Errorf("Expected event type sampling, got %s", events[0].EventType)
	}
}

func TestScanEventRepo_FindAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewScanEventRepo(db)

	// Insert multiple events
	for i := 0; i < 3; i++ {
		event := &parser.ScanEvent{
			SpecimenID: "SP00" + string(rune('1'+i)),
			EventType:  "sampling",
			Timestamp:  time.Now(),
			Operator:    "N001",
			Location:    "护士站A",
		}
		repo.Insert(event)
	}

	events, err := repo.FindAll()
	if err != nil {
		t.Fatalf("Failed to find all scan events: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("Expected 3 events, got %d", len(events))
	}
}

func TestAnomalyRepo_Insert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAnomalyRepo(db)
	anomaly := &engine.Anomaly{
		ID:          "AN001",
		SpecimenID:  "SP001",
		Type:        engine.SkipNumber,
		NodeID:      "NODE001",
		Description: "跳号异常：序列不连续",
		DetectedAt:  time.Now(),
	}

	err := repo.Insert(anomaly)
	if err != nil {
		t.Fatalf("Failed to insert anomaly: %v", err)
	}

	anomalies, err := repo.FindBySpecimenID("SP001")
	if err != nil {
		t.Fatalf("Failed to find anomalies: %v", err)
	}

	if len(anomalies) != 1 {
		t.Fatalf("Expected 1 anomaly, got %d", len(anomalies))
	}

	if anomalies[0].Type != engine.SkipNumber {
		t.Errorf("Expected type SkipNumber, got %v", anomalies[0].Type)
	}
}

func TestAnomalyRepo_FindByType(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAnomalyRepo(db)

	// Insert anomalies of different types
	anomalies := []*engine.Anomaly{
		{ID: "AN001", SpecimenID: "SP001", Type: engine.SkipNumber, DetectedAt: time.Now()},
		{ID: "AN002", SpecimenID: "SP002", Type: engine.SkipNumber, DetectedAt: time.Now()},
		{ID: "AN003", SpecimenID: "SP003", Type: engine.TimeBacktrack, DetectedAt: time.Now()},
	}

	for _, a := range anomalies {
		repo.Insert(a)
	}

	skipAnomalies, err := repo.FindByType(engine.SkipNumber)
	if err != nil {
		t.Fatalf("Failed to find by type: %v", err)
	}

	if len(skipAnomalies) != 2 {
		t.Errorf("Expected 2 skip anomalies, got %d", len(skipAnomalies))
	}
}

func TestAnomalyRepo_FindByTimeRange(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAnomalyRepo(db)

	now := time.Now()
	anomalies := []*engine.Anomaly{
		{ID: "AN001", SpecimenID: "SP001", Type: engine.SkipNumber, DetectedAt: now.Add(-24 * time.Hour)},
		{ID: "AN002", SpecimenID: "SP002", Type: engine.TimeBacktrack, DetectedAt: now},
		{ID: "AN003", SpecimenID: "SP003", Type: engine.Timeout, DetectedAt: now.Add(24 * time.Hour)},
	}

	for _, a := range anomalies {
		repo.Insert(a)
	}

	// Query within a range that includes AN001 and AN002
	start := now.Add(-48 * time.Hour)
	end := now.Add(12 * time.Hour)

	results, err := repo.FindByTimeRange(start, end)
	if err != nil {
		t.Fatalf("Failed to find by time range: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 anomalies in time range, got %d", len(results))
	}
}

func TestAnomalyRepo_GetDepartmentStats(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAnomalyRepo(db)

	// Insert anomalies
	anomalies := []*engine.Anomaly{
		{ID: "AN001", SpecimenID: "SP001", Type: engine.SkipNumber, DetectedAt: time.Now()},
		{ID: "AN002", SpecimenID: "SP002", Type: engine.SkipNumber, DetectedAt: time.Now()},
		{ID: "AN003", SpecimenID: "SP003", Type: engine.TimeBacktrack, DetectedAt: time.Now()},
		{ID: "AN004", SpecimenID: "SP004", Type: engine.TimeBacktrack, DetectedAt: time.Now()},
		{ID: "AN005", SpecimenID: "SP005", Type: engine.TimeBacktrack, DetectedAt: time.Now()},
	}

	for _, a := range anomalies {
		repo.Insert(a)
	}

	stats, err := repo.GetDepartmentStats()
	if err != nil {
		t.Fatalf("Failed to get department stats: %v", err)
	}

	if stats[string(engine.SkipNumber)] != 2 {
		t.Errorf("Expected 2 skip anomalies, got %d", stats[string(engine.SkipNumber)])
	}

	if stats[string(engine.TimeBacktrack)] != 3 {
		t.Errorf("Expected 3 time backtrack anomalies, got %d", stats[string(engine.TimeBacktrack)])
	}
}

func TestAnomalyRepo_FindAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewAnomalyRepo(db)

	anomalies := []*engine.Anomaly{
		{ID: "AN001", SpecimenID: "SP001", Type: engine.SkipNumber, DetectedAt: time.Now()},
		{ID: "AN002", SpecimenID: "SP002", Type: engine.TimeBacktrack, DetectedAt: time.Now()},
	}

	for _, a := range anomalies {
		repo.Insert(a)
	}

	all, err := repo.FindAll()
	if err != nil {
		t.Fatalf("Failed to find all: %v", err)
	}

	if len(all) != 2 {
		t.Errorf("Expected 2 anomalies, got %d", len(all))
	}
}

func TestStore_GetStats(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewStore(db)

	// Insert some data
	anomalies := []*engine.Anomaly{
		{ID: "AN001", SpecimenID: "SP001", Type: engine.SkipNumber, DetectedAt: time.Now()},
		{ID: "AN002", SpecimenID: "SP001", Type: engine.TimeBacktrack, DetectedAt: time.Now()},
		{ID: "AN003", SpecimenID: "SP002", Type: engine.Timeout, DetectedAt: time.Now()},
	}

	for _, a := range anomalies {
		store.AnomalyRepo().Insert(a)
	}

	stats, err := store.GetStats()
	if err != nil {
		t.Fatalf("Failed to get stats: %v", err)
	}

	if stats.TotalAnomalies != 3 {
		t.Errorf("Expected total 3, got %d", stats.TotalAnomalies)
	}

	if stats.BySpecimen["SP001"] != 2 {
		t.Errorf("Expected SP001 to have 2 anomalies, got %d", stats.BySpecimen["SP001"])
	}
}

func TestStore_ExportAnomaliesJSON(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewStore(db)

	anomaly := &engine.Anomaly{
		ID:          "AN001",
		SpecimenID:  "SP001",
		Type:        engine.SkipNumber,
		Description: "Test anomaly",
		DetectedAt:  time.Now(),
	}

	store.AnomalyRepo().Insert(anomaly)

	jsonData, err := store.ExportAnomaliesJSON()
	if err != nil {
		t.Fatalf("Failed to export anomalies: %v", err)
	}

	if len(jsonData) == 0 {
		t.Error("Expected non-empty JSON data")
	}
}

func TestSpecimenRepo_Insert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSpecimenRepo(db)
	spec := &Specimen{
		ID:              "SP001",
		PatientID:       "P001",
		PatientName:     "张三",
		TestType:        "血常规",
		ApplicationTime: time.Now(),
		Department:      "检验科",
	}

	err := repo.Insert(spec)
	if err != nil {
		t.Fatalf("Failed to insert specimen: %v", err)
	}

	found, err := repo.FindByID("SP001")
	if err != nil {
		t.Fatalf("Failed to find specimen: %v", err)
	}

	if found.PatientName != "张三" {
		t.Errorf("Expected patient name 张三, got %s", found.PatientName)
	}
}

func TestSpecimenRepo_FindAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSpecimenRepo(db)

	specimens := []*Specimen{
		{ID: "SP001", PatientID: "P001", PatientName: "张三", TestType: "血常规", ApplicationTime: time.Now()},
		{ID: "SP002", PatientID: "P002", PatientName: "李四", TestType: "尿常规", ApplicationTime: time.Now()},
	}

	for _, s := range specimens {
		repo.Insert(s)
	}

	all, err := repo.FindAll()
	if err != nil {
		t.Fatalf("Failed to find all specimens: %v", err)
	}

	if len(all) != 2 {
		t.Errorf("Expected 2 specimens, got %d", len(all))
	}
}

func TestTimelineNodeRepo_Insert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewTimelineNodeRepo(db)
	parentID := "NODE001"
	node := &TimelineNode{
		ID:         "NODE002",
		SpecimenID: "SP001",
		NodeType:   "transit",
		Timestamp:  time.Now(),
		ParentNodeID: &parentID,
	}

	err := repo.Insert(node)
	if err != nil {
		t.Fatalf("Failed to insert timeline node: %v", err)
	}

	nodes, err := repo.FindBySpecimenID("SP001")
	if err != nil {
		t.Fatalf("Failed to find timeline nodes: %v", err)
	}

	if len(nodes) != 1 {
		t.Fatalf("Expected 1 node, got %d", len(nodes))
	}

	if nodes[0].NodeType != "transit" {
		t.Errorf("Expected node type transit, got %s", nodes[0].NodeType)
	}
}

func TestDepartmentRepo_Insert(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewDepartmentRepo(db)
	dept := &Department{
		Name:    "检验科",
		Contact: "010-12345678",
	}

	err := repo.Insert(dept)
	if err != nil {
		t.Fatalf("Failed to insert department: %v", err)
	}

	all, err := repo.FindAll()
	if err != nil {
		t.Fatalf("Failed to find all departments: %v", err)
	}

	if len(all) != 1 {
		t.Errorf("Expected 1 department, got %d", len(all))
	}

	if all[0].Name != "检验科" {
		t.Errorf("Expected name 检验科, got %s", all[0].Name)
	}
}