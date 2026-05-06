package parser

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ScanEvent represents a barcode scan event
type ScanEvent struct {
	SpecimenID string    `json:"specimen_id"`
	EventType  string    `json:"event_type"`
	Timestamp  time.Time `json:"timestamp"`
	Operator   string    `json:"operator"`
	Location   string    `json:"location"`
}

// NodeType represents the type of timeline node
type NodeType string

const (
	NodeSampling  NodeType = "sampling"
	NodeTransit   NodeType = "transit"
	NodeReceive   NodeType = "receive"
	NodeInspect   NodeType = "inspect"
	NodeAuthorize NodeType = "authorize"
)

// ParseCSV parses CSV file into ScanEvent slice
func ParseCSV(filename string) ([]ScanEvent, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	events := make([]ScanEvent, 0, len(records)-1)
	for i, record := range records {
		if i == 0 { // skip header
			continue
		}
		if len(record) < 5 {
			continue
		}
		ts, _ := time.Parse(time.RFC3339, record[2])
		events = append(events, ScanEvent{
			SpecimenID: record[0],
			EventType:  record[1],
			Timestamp:  ts,
			Operator:   record[3],
			Location:   record[4],
		})
	}
	return events, nil
}

// ParseJSON parses JSON file into ScanEvent slice
func ParseJSON(filename string) ([]ScanEvent, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var events []ScanEvent
	if err := json.Unmarshal(data, &events); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return events, nil
}

// ValidateEvent validates a scan event
func ValidateEvent(e *ScanEvent) error {
	if e.SpecimenID == "" {
		return fmt.Errorf("specimen_id is required")
	}
	if e.EventType == "" {
		return fmt.Errorf("event_type is required")
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	return nil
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

// ParseSpecimensCSV parses specimens CSV file
func ParseSpecimensCSV(filename string) ([]Specimen, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	specimens := make([]Specimen, 0, len(records)-1)
	for i, record := range records {
		if i == 0 { // skip header
			continue
		}
		if len(record) < 5 {
			continue
		}
		ts, _ := time.Parse(time.RFC3339, record[3])
		specimens = append(specimens, Specimen{
			ID:              "SP" + fmt.Sprintf("%03d", i),
			PatientID:       record[0],
			PatientName:     record[1],
			TestType:        record[2],
			ApplicationTime: ts,
			Department:      record[4],
		})
	}
	return specimens, nil
}

// ParseScanEventsCSV parses scan events CSV file
func ParseScanEventsCSV(filename string) ([]*ScanEvent, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	events := make([]*ScanEvent, 0, len(records)-1)
	for i, record := range records {
		if i == 0 { // skip header
			continue
		}
		if len(record) < 5 {
			continue
		}
		ts, _ := time.Parse(time.RFC3339, record[2])
		events = append(events, &ScanEvent{
			SpecimenID: record[0],
			EventType:  record[1],
			Timestamp:  ts,
			Operator:   record[3],
			Location:   record[4],
		})
	}
	return events, nil
}

// ClassifyEvent converts event type to node type
func ClassifyEvent(eventType string) NodeType {
	switch eventType {
	case "采样", "sampling":
		return NodeSampling
	case "回送", "transit":
		return NodeTransit
	case "签收", "receive":
		return NodeReceive
	case "审核", "inspect":
		return NodeInspect
	case "授权", "authorize":
		return NodeAuthorize
	default:
		return NodeTransit
	}
}