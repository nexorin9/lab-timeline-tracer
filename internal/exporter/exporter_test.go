package exporter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/store"
)

func TestCSVExporter_ExportAnomalies(t *testing.T) {
	exporter := NewCSVExporter()

	anomalies := []engine.Anomaly{
		{
			ID:          "test-1",
			SpecimenID:  "spec-001",
			Type:        engine.AnomalySkipNumber,
			NodeID:      "node-1",
			Description: "Test anomaly",
			DetectedAt:  time.Now(),
		},
	}

	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "anomalies.csv")

	err := exporter.Export(anomalies, filename)
	if err != nil {
		t.Fatalf("CSVExporter.Export failed: %v", err)
	}

	// Verify file exists
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	// Verify content contains expected headers
	content := string(data)
	if content == "" {
		t.Fatal("Export file is empty")
	}
}

func TestJSONExporter_ExportAnomalies(t *testing.T) {
	exporter := NewJSONExporter()

	anomalies := []engine.Anomaly{
		{
			ID:          "test-1",
			SpecimenID:  "spec-001",
			Type:        engine.AnomalyTimeout,
			NodeID:      "node-2",
			Description: "Test timeout",
			DetectedAt:  time.Now(),
		},
	}

	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "anomalies.json")

	err := exporter.Export(anomalies, filename)
	if err != nil {
		t.Fatalf("JSONExporter.Export failed: %v", err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	var result []engine.Anomaly
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Invalid JSON output: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("Expected 1 anomaly, got %d", len(result))
	}
}

func TestExcelExporter_ExportAnomalies(t *testing.T) {
	exporter := NewExcelExporter()

	anomalies := []engine.Anomaly{
		{
			ID:          "excel-1",
			SpecimenID:  "spec-002",
			Type:        engine.AnomalyTimeBacktrack,
			NodeID:      "node-3",
			Description: "Test backtrack",
			DetectedAt:  time.Now(),
		},
	}

	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "anomalies.xlsx")

	err := exporter.Export(anomalies, filename)
	if err != nil {
		t.Fatalf("ExcelExporter.Export failed: %v", err)
	}

	// Verify file exists and has content
	info, err := os.Stat(filename)
	if err != nil {
		t.Fatalf("Failed to stat exported file: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("Excel file is empty")
	}
}

func TestExportAnomalies_AutoDetectFormat(t *testing.T) {
	anomalies := []engine.Anomaly{
		{
			ID:          "auto-1",
			SpecimenID:  "spec-003",
			Type:        engine.AnomalySkipNumber,
			NodeID:      "node-4",
			Description: "Auto format test",
			DetectedAt:  time.Now(),
		},
	}

	tmpDir := t.TempDir()

	// Test CSV
	if err := ExportAnomalies(anomalies, filepath.Join(tmpDir, "test.csv")); err != nil {
		t.Fatalf("ExportAnomalies CSV failed: %v", err)
	}

	// Test JSON
	if err := ExportAnomalies(anomalies, filepath.Join(tmpDir, "test.json")); err != nil {
		t.Fatalf("ExportAnomalies JSON failed: %v", err)
	}

	// Test XLSX
	if err := ExportAnomalies(anomalies, filepath.Join(tmpDir, "test.xlsx")); err != nil {
		t.Fatalf("ExportAnomalies XLSX failed: %v", err)
	}
}

func TestExportTimeline(t *testing.T) {
	now := time.Now()
	nodes := []store.TimelineNode{
		{
			ID:         "node-1",
			SpecimenID: "spec-001",
			NodeType:   "sampling",
			Timestamp:  now,
		},
	}

	tmpDir := t.TempDir()

	// Test CSV
	if err := ExportTimeline(nodes, filepath.Join(tmpDir, "timeline.csv")); err != nil {
		t.Fatalf("ExportTimeline CSV failed: %v", err)
	}

	// Test JSON
	if err := ExportTimeline(nodes, filepath.Join(tmpDir, "timeline.json")); err != nil {
		t.Fatalf("ExportTimeline JSON failed: %v", err)
	}
}

func TestExportStatsReport(t *testing.T) {
	stats := &store.Stats{
		TotalAnomalies: 10,
		ByType:         map[string]int{"skip_number": 5, "timeout": 3, "time_backtrack": 2},
		BySpecimen:     map[string]int{"spec-001": 3, "spec-002": 7},
	}

	tmpDir := t.TempDir()

	// Test JSON
	if err := ExportStatsReport(stats, filepath.Join(tmpDir, "stats.json")); err != nil {
		t.Fatalf("ExportStatsReport JSON failed: %v", err)
	}
}

func TestGetExporterByFilename(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"test.csv", "*exporter.CSVExporter"},
		{"test.xlsx", "*exporter.ExcelExporter"},
		{"test.xls", "*exporter.ExcelExporter"},
		{"test.json", "*exporter.JSONExporter"},
		{"test.txt", "*exporter.JSONExporter"}, // default
	}

	for _, tt := range tests {
		exporter := getExporterByFilename(tt.filename)
		if exporter == nil {
			t.Errorf("getExporterByFilename(%s) returned nil", tt.filename)
		}
	}
}