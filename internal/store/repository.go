package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/parser"
)

// ScanEventRepository handles scan event CRUD operations
type ScanEventRepository interface {
	Insert(event *parser.ScanEvent) error
	FindBySpecimenID(specimenID string) ([]*parser.ScanEvent, error)
	FindAll() ([]*parser.ScanEvent, error)
}

type scanEventRepo struct {
	db *sql.DB
}

// NewScanEventRepo creates a new scan event repository
func NewScanEventRepo(db *sql.DB) ScanEventRepository {
	return &scanEventRepo{db: db}
}

func (r *scanEventRepo) Insert(event *parser.ScanEvent) error {
	_, err := r.db.Exec(
		"INSERT INTO scan_events (specimen_id, event_type, timestamp, operator, location) VALUES (?, ?, ?, ?, ?)",
		event.SpecimenID, event.EventType, event.Timestamp, event.Operator, event.Location,
	)
	return err
}

func (r *scanEventRepo) FindBySpecimenID(specimenID string) ([]*parser.ScanEvent, error) {
	rows, err := r.db.Query(
		"SELECT specimen_id, event_type, timestamp, operator, location FROM scan_events WHERE specimen_id = ?",
		specimenID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*parser.ScanEvent
	for rows.Next() {
		var e parser.ScanEvent
		if err := rows.Scan(&e.SpecimenID, &e.EventType, &e.Timestamp, &e.Operator, &e.Location); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

func (r *scanEventRepo) FindAll() ([]*parser.ScanEvent, error) {
	rows, err := r.db.Query("SELECT specimen_id, event_type, timestamp, operator, location FROM scan_events")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*parser.ScanEvent
	for rows.Next() {
		var e parser.ScanEvent
		if err := rows.Scan(&e.SpecimenID, &e.EventType, &e.Timestamp, &e.Operator, &e.Location); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

// AnomalyRepository handles anomaly CRUD operations
type AnomalyRepository interface {
	Insert(anomaly *engine.Anomaly) error
	FindBySpecimenID(specimenID string) ([]*engine.Anomaly, error)
	FindByType(anomalyType engine.AnomalyType) ([]*engine.Anomaly, error)
	FindAll() ([]*engine.Anomaly, error)
	FindByTimeRange(start, end time.Time) ([]*engine.Anomaly, error)
	GetDepartmentStats() (map[string]int, error)
}

type anomalyRepo struct {
	db *sql.DB
}

// NewAnomalyRepo creates a new anomaly repository
func NewAnomalyRepo(db *sql.DB) AnomalyRepository {
	return &anomalyRepo{db: db}
}

func (r *anomalyRepo) Insert(anomaly *engine.Anomaly) error {
	_, err := r.db.Exec(
		"INSERT INTO anomalies (id, specimen_id, anomaly_type, node_id, description, detected_at) VALUES (?, ?, ?, ?, ?, ?)",
		anomaly.ID, anomaly.SpecimenID, anomaly.Type, anomaly.NodeID, anomaly.Description, anomaly.DetectedAt,
	)
	return err
}

func (r *anomalyRepo) FindBySpecimenID(specimenID string) ([]*engine.Anomaly, error) {
	rows, err := r.db.Query(
		"SELECT id, specimen_id, anomaly_type, node_id, description, detected_at FROM anomalies WHERE specimen_id = ?",
		specimenID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anomalies []*engine.Anomaly
	for rows.Next() {
		var a engine.Anomaly
		if err := rows.Scan(&a.ID, &a.SpecimenID, &a.Type, &a.NodeID, &a.Description, &a.DetectedAt); err != nil {
			return nil, err
		}
		anomalies = append(anomalies, &a)
	}
	return anomalies, nil
}

func (r *anomalyRepo) FindByType(anomalyType engine.AnomalyType) ([]*engine.Anomaly, error) {
	rows, err := r.db.Query(
		"SELECT id, specimen_id, anomaly_type, node_id, description, detected_at FROM anomalies WHERE anomaly_type = ?",
		anomalyType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anomalies []*engine.Anomaly
	for rows.Next() {
		var a engine.Anomaly
		if err := rows.Scan(&a.ID, &a.SpecimenID, &a.Type, &a.NodeID, &a.Description, &a.DetectedAt); err != nil {
			return nil, err
		}
		anomalies = append(anomalies, &a)
	}
	return anomalies, nil
}

func (r *anomalyRepo) FindAll() ([]*engine.Anomaly, error) {
	rows, err := r.db.Query("SELECT id, specimen_id, anomaly_type, node_id, description, detected_at FROM anomalies")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anomalies []*engine.Anomaly
	for rows.Next() {
		var a engine.Anomaly
		if err := rows.Scan(&a.ID, &a.SpecimenID, &a.Type, &a.NodeID, &a.Description, &a.DetectedAt); err != nil {
			return nil, err
		}
		anomalies = append(anomalies, &a)
	}
	return anomalies, nil
}

func (r *anomalyRepo) FindByTimeRange(start, end time.Time) ([]*engine.Anomaly, error) {
	rows, err := r.db.Query(
		"SELECT id, specimen_id, anomaly_type, node_id, description, detected_at FROM anomalies WHERE detected_at BETWEEN ? AND ?",
		start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var anomalies []*engine.Anomaly
	for rows.Next() {
		var a engine.Anomaly
		if err := rows.Scan(&a.ID, &a.SpecimenID, &a.Type, &a.NodeID, &a.Description, &a.DetectedAt); err != nil {
			return nil, err
		}
		anomalies = append(anomalies, &a)
	}
	return anomalies, nil
}

func (r *anomalyRepo) GetDepartmentStats() (map[string]int, error) {
	// This would require joining with scan_events to get department info
	// Simplified version returning anomaly counts
	rows, err := r.db.Query("SELECT anomaly_type, COUNT(*) FROM anomalies GROUP BY anomaly_type")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var at string
		var count int
		if err := rows.Scan(&at, &count); err != nil {
			return nil, err
		}
		stats[at] = count
	}
	return stats, nil
}

// Store combines all repositories
type Store struct {
	db             *sql.DB
	scanEventRepo  ScanEventRepository
	anomalyRepo    AnomalyRepository
	specimenRepo   SpecimenRepository
	alertRepo      AlertRepository
}

// NewStore creates a new store
func NewStore(db *sql.DB) *Store {
	return &Store{
		db:            db,
		scanEventRepo: NewScanEventRepo(db),
		anomalyRepo:   NewAnomalyRepo(db),
		specimenRepo:  NewSpecimenRepo(db),
		alertRepo:     NewAlertRepo(db),
	}
}

// ScanEventRepo returns the scan event repository
func (s *Store) ScanEventRepo() ScanEventRepository {
	return s.scanEventRepo
}

// AnomalyRepo returns the anomaly repository
func (s *Store) AnomalyRepo() AnomalyRepository {
	return s.anomalyRepo
}

// SpecimenRepo returns the specimen repository
func (s *Store) SpecimenRepo() SpecimenRepository {
	return s.specimenRepo
}

// AlertRepo returns the alert repository
func (s *Store) AlertRepo() AlertRepository {
	return s.alertRepo
}

// PersistAlert persists an alert to the database
func (s *Store) PersistAlert(alert *engine.Alert) error {
	return s.alertRepo.Insert(alert)
}

// TimelineNode represents a timeline node for storage
type TimelineNode struct {
	ID          string     `json:"id"`
	SpecimenID  string     `json:"specimen_id"`
	NodeType    string     `json:"node_type"`
	Timestamp   time.Time  `json:"timestamp"`
	ParentNodeID *string   `json:"parent_node_id,omitempty"`
	DataJSON    *string    `json:"data_json,omitempty"`
}

// TimelineNodeRepository handles timeline node CRUD
type TimelineNodeRepository interface {
	Insert(node *TimelineNode) error
	FindBySpecimenID(specimenID string) ([]*TimelineNode, error)
}

type timelineNodeRepo struct {
	db *sql.DB
}

func NewTimelineNodeRepo(db *sql.DB) TimelineNodeRepository {
	return &timelineNodeRepo{db: db}
}

func (r *timelineNodeRepo) Insert(node *TimelineNode) error {
	dataJSON := ""
	if node.DataJSON != nil {
		dataJSON = *node.DataJSON
	}
	parentID := ""
	if node.ParentNodeID != nil {
		parentID = *node.ParentNodeID
	}
	_, err := r.db.Exec(
		"INSERT INTO timeline_nodes (id, specimen_id, node_type, timestamp, parent_node_id, data_json) VALUES (?, ?, ?, ?, ?, ?)",
		node.ID, node.SpecimenID, node.NodeType, node.Timestamp, parentID, dataJSON,
	)
	return err
}

func (r *timelineNodeRepo) FindBySpecimenID(specimenID string) ([]*TimelineNode, error) {
	rows, err := r.db.Query(
		"SELECT id, specimen_id, node_type, timestamp, parent_node_id, data_json FROM timeline_nodes WHERE specimen_id = ?",
		specimenID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []*TimelineNode
	for rows.Next() {
		var n TimelineNode
		var parentID, dataJSON sql.NullString
		if err := rows.Scan(&n.ID, &n.SpecimenID, &n.NodeType, &n.Timestamp, &parentID, &dataJSON); err != nil {
			return nil, err
		}
		if parentID.Valid {
			n.ParentNodeID = &parentID.String
		}
		if dataJSON.Valid {
			n.DataJSON = &dataJSON.String
		}
		nodes = append(nodes, &n)
	}
	return nodes, nil
}

// Department represents a department
type Department struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
}

// DepartmentRepository handles department CRUD
type DepartmentRepository interface {
	Insert(dept *Department) error
	FindAll() ([]*Department, error)
}

// SpecimenRepository handles specimen CRUD
type SpecimenRepository interface {
	Insert(spec *Specimen) error
	FindByID(id string) (*Specimen, error)
	FindAll() ([]*Specimen, error)
}

type specimenRepo struct {
	db *sql.DB
}

func NewSpecimenRepo(db *sql.DB) SpecimenRepository {
	return &specimenRepo{db: db}
}

func (r *specimenRepo) Insert(spec *Specimen) error {
	_, err := r.db.Exec(
		"INSERT INTO specimens (id, patient_id, patient_name, test_type, application_time, department) VALUES (?, ?, ?, ?, ?, ?)",
		spec.ID, spec.PatientID, spec.PatientName, spec.TestType, spec.ApplicationTime, spec.Department,
	)
	return err
}

func (r *specimenRepo) FindByID(id string) (*Specimen, error) {
	row := r.db.QueryRow(
		"SELECT id, patient_id, patient_name, test_type, application_time, department FROM specimens WHERE id = ?",
		id,
	)
	var s Specimen
	err := row.Scan(&s.ID, &s.PatientID, &s.PatientName, &s.TestType, &s.ApplicationTime, &s.Department)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *specimenRepo) FindAll() ([]*Specimen, error) {
	rows, err := r.db.Query("SELECT id, patient_id, patient_name, test_type, application_time, department FROM specimens")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var specimens []*Specimen
	for rows.Next() {
		var s Specimen
		if err := rows.Scan(&s.ID, &s.PatientID, &s.PatientName, &s.TestType, &s.ApplicationTime, &s.Department); err != nil {
			return nil, err
		}
		specimens = append(specimens, &s)
	}
	return specimens, nil
}

// Specimen represents a test specimen
type Specimen struct {
	ID              string    `json:"id"`
	PatientID       string    `json:"patient_id"`
	PatientName     string    `json:"patient_name"`
	TestType        string    `json:"test_type"`
	ApplicationTime time.Time `json:"application_time"`
	Department      string    `json:"department"`
}

type departmentRepo struct {
	db *sql.DB
}

func NewDepartmentRepo(db *sql.DB) DepartmentRepository {
	return &departmentRepo{db: db}
}

func (r *departmentRepo) Insert(dept *Department) error {
	result, err := r.db.Exec(
		"INSERT INTO departments (name, contact) VALUES (?, ?)",
		dept.Name, dept.Contact,
	)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	dept.ID = id
	return nil
}

func (r *departmentRepo) FindAll() ([]*Department, error) {
	rows, err := r.db.Query("SELECT id, name, contact FROM departments")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var depts []*Department
	for rows.Next() {
		var d Department
		if err := rows.Scan(&d.ID, &d.Name, &d.Contact); err != nil {
			return nil, err
		}
		depts = append(depts, &d)
	}
	return depts, nil
}

// AlertRepository handles alert CRUD operations
type AlertRepository interface {
	Insert(alert *engine.Alert) error
	FindByAnomalyID(anomalyID string) ([]*engine.Alert, error)
	FindBySeverity(severity string) ([]*engine.Alert, error)
	FindUnacknowledged() ([]*engine.Alert, error)
	Acknowledge(id string, acknowledgedBy string) error
}

type alertRepo struct {
	db *sql.DB
}

// NewAlertRepo creates a new alert repository
func NewAlertRepo(db *sql.DB) AlertRepository {
	return &alertRepo{db: db}
}

func (r *alertRepo) Insert(alert *engine.Alert) error {
	_, err := r.db.Exec(
		"INSERT INTO alerts (id, anomaly_id, severity, message, acknowledged, acknowledged_by, acknowledged_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		alert.ID, alert.AnomalyID, string(alert.Severity), alert.Message, 0, alert.AcknowledgedBy, alert.AcknowledgedAt,
	)
	return err
}

func (r *alertRepo) FindByAnomalyID(anomalyID string) ([]*engine.Alert, error) {
	rows, err := r.db.Query(
		"SELECT id, anomaly_id, severity, message, acknowledged, acknowledged_by, acknowledged_at FROM alerts WHERE anomaly_id = ?",
		anomalyID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*engine.Alert
	for rows.Next() {
		var a engine.Alert
		var sev string
		var ackBy sql.NullString
		var ackAt sql.NullString
		if err := rows.Scan(&a.ID, &a.AnomalyID, &sev, &a.Message, &a.Acknowledged, &ackBy, &ackAt); err != nil {
			return nil, err
		}
		a.Severity = engine.SeverityFromString(sev)
		a.Acknowledged = a.Acknowledged != 0
		if ackBy.Valid {
			a.AcknowledgedBy = ackBy.String
		}
		if ackAt.Valid {
			a.AcknowledgedAt = ackAt.Time
		}
		alerts = append(alerts, &a)
	}
	return alerts, nil
}

func (r *alertRepo) FindBySeverity(severity string) ([]*engine.Alert, error) {
	rows, err := r.db.Query(
		"SELECT id, anomaly_id, severity, message, acknowledged, acknowledged_by, acknowledged_at FROM alerts WHERE severity = ?",
		severity,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*engine.Alert
	for rows.Next() {
		var a engine.Alert
		var sev string
		var ackBy sql.NullString
		var ackAt sql.NullString
		if err := rows.Scan(&a.ID, &a.AnomalyID, &sev, &a.Message, &a.Acknowledged, &ackBy, &ackAt); err != nil {
			return nil, err
		}
		a.Severity = engine.SeverityFromString(sev)
		a.Acknowledged = a.Acknowledged != 0
		if ackBy.Valid {
			a.AcknowledgedBy = ackBy.String
		}
		if ackAt.Valid {
			a.AcknowledgedAt = ackAt.Time
		}
		alerts = append(alerts, &a)
	}
	return alerts, nil
}

func (r *alertRepo) FindUnacknowledged() ([]*engine.Alert, error) {
	rows, err := r.db.Query(
		"SELECT id, anomaly_id, severity, message, acknowledged, acknowledged_by, acknowledged_at FROM alerts WHERE acknowledged = 0",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*engine.Alert
	for rows.Next() {
		var a engine.Alert
		var sev string
		var ackBy sql.NullString
		var ackAt sql.NullString
		if err := rows.Scan(&a.ID, &a.AnomalyID, &sev, &a.Message, &a.Acknowledged, &ackBy, &ackAt); err != nil {
			return nil, err
		}
		a.Severity = engine.SeverityFromString(sev)
		a.Acknowledged = a.Acknowledged != 0
		if ackBy.Valid {
			a.AcknowledgedBy = ackBy.String
		}
		if ackAt.Valid {
			a.AcknowledgedAt = ackAt.Time
		}
		alerts = append(alerts, &a)
	}
	return alerts, nil
}

func (r *alertRepo) Acknowledge(id string, acknowledgedBy string) error {
	_, err := r.db.Exec(
		"UPDATE alerts SET acknowledged = 1, acknowledged_by = ?, acknowledged_at = CURRENT_TIMESTAMP WHERE id = ?",
		acknowledgedBy, id,
	)
	return err
}

// Stats holds statistics data
type Stats struct {
	TotalAnomalies  int            `json:"total_anomalies"`
	ByType          map[string]int `json:"by_type"`
	BySpecimen      map[string]int `json:"by_specimen"`
}

// GetStats returns overall statistics
func (s *Store) GetStats() (*Stats, error) {
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		return nil, err
	}

	stats := &Stats{
		TotalAnomalies: len(anomalies),
		ByType:         make(map[string]int),
		BySpecimen:     make(map[string]int),
	}

	for _, a := range anomalies {
		stats.ByType[string(a.Type)]++
		stats.BySpecimen[a.SpecimenID]++
	}

	return stats, nil
}

// ExportAnomaliesJSON exports anomalies as JSON
func (s *Store) ExportAnomaliesJSON() ([]byte, error) {
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(anomalies, "", "  ")
}