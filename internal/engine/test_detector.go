package engine

import (
	"testing"
	"time"

	"lab-timeline-tracer/internal/dag"
)

func TestNewDetector(t *testing.T) {
	d := NewDetector()
	if d == nil {
		t.Fatal("NewDetector returned nil")
	}
	if len(d.rules) != 3 {
		t.Errorf("expected 3 rules, got %d", len(d.rules))
	}
}

func TestDetectSkipNumber(t *testing.T) {
	d := NewDetector()

	// Test case: normal sequence (no anomaly)
	nodes := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: time.Now().Add(-3 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: time.Now().Add(-2 * time.Hour), ParentIDs: []string{"node1"}},
		{ID: "node3", SpecimenID: "SP001", Timestamp: time.Now().Add(-1 * time.Hour), ParentIDs: []string{"node2"}},
	}
	anomalies := d.DetectSkipNumber(nodes)
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies for normal sequence, got %d", len(anomalies))
	}

	// Test case: skip anomaly - wrong parent
	nodesWithSkip := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: time.Now().Add(-3 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: time.Now().Add(-2 * time.Hour), ParentIDs: []string{"wrong_parent"}},
	}
	anomalies = d.DetectSkipNumber(nodesWithSkip)
	if len(anomalies) != 1 {
		t.Errorf("expected 1 skip anomaly, got %d", len(anomalies))
	}
	if anomalies[0].Type != AnomalySkipNumber {
		t.Errorf("expected AnomalySkipNumber, got %s", anomalies[0].Type)
	}

	// Test case: single node (no anomaly possible)
	singleNode := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: time.Now()},
	}
	anomalies = d.DetectSkipNumber(singleNode)
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies for single node, got %d", len(anomalies))
	}
}

func TestDetectTimeBacktrack(t *testing.T) {
	d := NewDetector()

	// Test case: normal time progression (no anomaly)
	now := time.Now()
	nodes := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-3 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-2 * time.Hour)},
		{ID: "node3", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour)},
	}
	anomalies := d.DetectTimeBacktrack(nodes)
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies for normal time progression, got %d", len(anomalies))
	}

	// Test case: time backtrack anomaly
	nodesWithBacktrack := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-2 * time.Hour)}, // before node1
	}
	anomalies = d.DetectTimeBacktrack(nodesWithBacktrack)
	if len(anomalies) != 1 {
		t.Errorf("expected 1 time backtrack anomaly, got %d", len(anomalies))
	}
	if anomalies[0].Type != AnomalyTimeBacktrack {
		t.Errorf("expected AnomalyTimeBacktrack, got %s", anomalies[0].Type)
	}

	// Test case: single node (no anomaly possible)
	singleNode := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: time.Now()},
	}
	anomalies = d.DetectTimeBacktrack(singleNode)
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies for single node, got %d", len(anomalies))
	}
}

func TestDetectTimeout(t *testing.T) {
	d := NewDetector()

	// Test case: normal intervals (no anomaly)
	now := time.Now()
	nodes := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-3 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-2 * time.Hour)},
		{ID: "node3", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour)},
	}
	anomalies := d.DetectTimeout(nodes)
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies for normal intervals, got %d", len(anomalies))
	}

	// Test case: timeout anomaly (>2 hours)
	nodesWithTimeout := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-5 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour)}, // 4 hours after node1
	}
	anomalies = d.DetectTimeout(nodesWithTimeout)
	if len(anomalies) != 1 {
		t.Errorf("expected 1 timeout anomaly, got %d", len(anomalies))
	}
	if anomalies[0].Type != AnomalyTimeout {
		t.Errorf("expected AnomalyTimeout, got %s", anomalies[0].Type)
	}

	// Test case: exactly at threshold (no anomaly)
	nodesAtThreshold := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-3 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour)}, // exactly 2 hours
	}
	anomalies = d.DetectTimeout(nodesAtThreshold)
	// Should not trigger since 2 hours == threshold, not > threshold
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies at exact threshold, got %d", len(anomalies))
	}
}

func TestDetectAll(t *testing.T) {
	d := NewDetector()

	// Test case: all anomalies detected
	now := time.Now()
	nodes := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-5 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour), ParentIDs: []string{"wrong_parent"}}, // skip + timeout
		{ID: "node3", SpecimenID: "SP001", Timestamp: now.Add(-4 * time.Hour)}, // time backtrack
	}
	anomalies := d.DetectAll(nodes)
	if len(anomalies) < 3 {
		t.Errorf("expected at least 3 anomalies (skip + timeout + backtrack), got %d", len(anomalies))
	}

	// Test case: no anomalies
	normalNodes := []*dag.TimelineNode{
		{ID: "node1", SpecimenID: "SP001", Timestamp: now.Add(-3 * time.Hour)},
		{ID: "node2", SpecimenID: "SP001", Timestamp: now.Add(-2 * time.Hour), ParentIDs: []string{"node1"}},
		{ID: "node3", SpecimenID: "SP001", Timestamp: now.Add(-1 * time.Hour), ParentIDs: []string{"node2"}},
	}
	anomalies = d.DetectAll(normalNodes)
	if len(anomalies) != 0 {
		t.Errorf("expected no anomalies for normal sequence, got %d", len(anomalies))
	}
}

func TestGenerateReport(t *testing.T) {
	d := NewDetector()

	// Test case: no anomalies
	report := d.GenerateReport([]Anomaly{})
	if report != "No anomalies detected" {
		t.Errorf("expected 'No anomalies detected', got '%s'", report)
	}

	// Test case: with anomalies
	anomalies := []Anomaly{
		{
			ID:          "skip-1",
			SpecimenID:  "SP001",
			Type:        AnomalySkipNumber,
			NodeID:      "node2",
			Description: "Node node2 has unexpected parent",
			DetectedAt:  time.Now(),
		},
	}
	report = d.GenerateReport(anomalies)
	if report == "" {
		t.Error("expected non-empty report")
	}
	if len(report) < 20 {
		t.Error("report too short")
	}
}

func TestAnomalyStruct(t *testing.T) {
	// Test Anomaly struct initialization
	a := Anomaly{
		ID:          "test-anomaly-1",
		SpecimenID:  "SP001",
		Type:        AnomalyTimeout,
		NodeID:      "node3",
		Description: "Test anomaly description",
		DetectedAt:  time.Now(),
	}
	if a.ID != "test-anomaly-1" {
		t.Errorf("expected ID 'test-anomaly-1', got '%s'", a.ID)
	}
	if a.Type != AnomalyTimeout {
		t.Errorf("expected Type AnomalyTimeout, got '%s'", a.Type)
	}
}

func TestDetectionRuleStruct(t *testing.T) {
	// Test DetectionRule struct
	rule := DetectionRule{
		Type:       AnomalySkipNumber,
		Threshold:  1 * time.Hour,
		Description: "Test rule",
	}
	if rule.Type != AnomalySkipNumber {
		t.Errorf("expected Type AnomalySkipNumber, got '%s'", rule.Type)
	}
	if rule.Threshold != 1*time.Hour {
		t.Errorf("expected Threshold 1h, got '%v'", rule.Threshold)
	}
}