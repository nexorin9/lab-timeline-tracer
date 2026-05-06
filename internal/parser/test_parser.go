package parser

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestScanEventJSON(t *testing.T) {
	event := ScanEvent{
		SpecimenID: "SP001",
		EventType:  "sampling",
		Timestamp:  time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC),
		Operator:   "张三",
		Location:   "护士站A",
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded ScanEvent
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.SpecimenID != event.SpecimenID {
		t.Errorf("SpecimenID mismatch: got %s, want %s", decoded.SpecimenID, event.SpecimenID)
	}
	if decoded.EventType != event.EventType {
		t.Errorf("EventType mismatch: got %s, want %s", decoded.EventType, event.EventType)
	}
}

func TestValidateEvent(t *testing.T) {
	tests := []struct {
		name    string
		event   ScanEvent
		wantErr bool
	}{
		{
			name: "valid event",
			event: ScanEvent{
				SpecimenID: "SP001",
				EventType:  "sampling",
				Timestamp:  time.Now(),
				Operator:   "张三",
				Location:   "护士站A",
			},
			wantErr: false,
		},
		{
			name: "missing specimen_id",
			event: ScanEvent{
				SpecimenID: "",
				EventType:  "sampling",
				Timestamp:  time.Now(),
			},
			wantErr: true,
		},
		{
			name: "missing event_type",
			event: ScanEvent{
				SpecimenID: "SP001",
				EventType:  "",
				Timestamp:  time.Now(),
			},
			wantErr: true,
		},
		{
			name: "zero timestamp",
			event: ScanEvent{
				SpecimenID: "SP001",
				EventType:  "sampling",
				Timestamp:  time.Time{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEvent(&tt.event)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEvent() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestClassifyEvent(t *testing.T) {
	tests := []struct {
		eventType string
		want      NodeType
	}{
		{"采样", NodeSampling},
		{"sampling", NodeSampling},
		{"回送", NodeTransit},
		{"transit", NodeTransit},
		{"签收", NodeReceive},
		{"receive", NodeReceive},
		{"审核", NodeInspect},
		{"inspect", NodeInspect},
		{"授权", NodeAuthorize},
		{"authorize", NodeAuthorize},
		{"unknown", NodeTransit},
	}

	for _, tt := range tests {
		t.Run(tt.eventType, func(t *testing.T) {
			got := ClassifyEvent(tt.eventType)
			if got != tt.want {
				t.Errorf("ClassifyEvent(%s) = %v, want %v", tt.eventType, got, tt.want)
			}
		})
	}
}

func TestParseCSV(t *testing.T) {
	content := `specimen_id,event_type,timestamp,operator,location
SP001,sampling,2026-05-07T10:30:00Z,张三,护士站A
SP001,transit,2026-05-07T10:45:00Z,李四,标本间`

	tmpfile, err := os.CreateTemp("", "test*.csv")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	events, err := ParseCSV(tmpfile.Name())
	if err != nil {
		t.Fatalf("ParseCSV failed: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}

	if events[0].SpecimenID != "SP001" {
		t.Errorf("expected SP001, got %s", events[0].SpecimenID)
	}
	if events[0].EventType != "sampling" {
		t.Errorf("expected sampling, got %s", events[0].EventType)
	}
	if events[1].EventType != "transit" {
		t.Errorf("expected transit, got %s", events[1].EventType)
	}
}

func TestParseJSON(t *testing.T) {
	content := `[
		{"specimen_id": "SP001", "event_type": "sampling", "timestamp": "2026-05-07T10:30:00Z", "operator": "张三", "location": "护士站A"},
		{"specimen_id": "SP001", "event_type": "transit", "timestamp": "2026-05-07T10:45:00Z", "operator": "李四", "location": "标本间"}
	]`

	tmpfile, err := os.CreateTemp("", "test*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	events, err := ParseJSON(tmpfile.Name())
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}

	if events[0].SpecimenID != "SP001" {
		t.Errorf("expected SP001, got %s", events[0].SpecimenID)
	}
	if events[1].Operator != "李四" {
		t.Errorf("expected 李四, got %s", events[1].Operator)
	}
}

func TestParseSpecimensCSV(t *testing.T) {
	content := `patient_id,patient_name,test_type,application_time,department
P001,王五,血常规,2026-05-07T09:00:00Z,内科
P002,赵六,尿常规,2026-05-07T09:15:00Z,外科`

	tmpfile, err := os.CreateTemp("", "test*.csv")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	specimens, err := ParseSpecimensCSV(tmpfile.Name())
	if err != nil {
		t.Fatalf("ParseSpecimensCSV failed: %v", err)
	}

	if len(specimens) != 2 {
		t.Errorf("expected 2 specimens, got %d", len(specimens))
	}

	if specimens[0].PatientID != "P001" {
		t.Errorf("expected P001, got %s", specimens[0].PatientID)
	}
	if specimens[0].PatientName != "王五" {
		t.Errorf("expected 王五, got %s", specimens[0].PatientName)
	}
	if specimens[1].TestType != "尿常规" {
		t.Errorf("expected 尿常规, got %s", specimens[1].TestType)
	}
}

func TestParseScanEventsCSV(t *testing.T) {
	content := `specimen_id,event_type,timestamp,operator,location
SP001,sampling,2026-05-07T10:30:00Z,张三,护士站A
SP001,transit,2026-05-07T10:45:00Z,李四,标本间`

	tmpfile, err := os.CreateTemp("", "test*.csv")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatalf("failed to close temp file: %v", err)
	}

	events, err := ParseScanEventsCSV(tmpfile.Name())
	if err != nil {
		t.Fatalf("ParseScanEventsCSV failed: %v", err)
	}

	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}

	if events[0].SpecimenID != "SP001" {
		t.Errorf("expected SP001, got %s", events[0].SpecimenID)
	}
	if events[0].Location != "护士站A" {
		t.Errorf("expected 护士站A, got %s", events[0].Location)
	}
}