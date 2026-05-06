package engine

import (
	"fmt"
	"time"

	"lab-timeline-tracer/internal/dag"
)

// AnomalyType represents the type of anomaly detected
type AnomalyType string

const (
	AnomalySkipNumber    AnomalyType = "skip_number"
	AnomalyTimeBacktrack AnomalyType = "time_backtrack"
	AnomalyTimeout       AnomalyType = "timeout"
)

// Anomaly represents a detected anomaly
type Anomaly struct {
	ID          string      `json:"id"`
	SpecimenID  string      `json:"specimen_id"`
	Type        AnomalyType `json:"anomaly_type"`
	NodeID      string      `json:"node_id"`
	Description string      `json:"description"`
	DetectedAt  time.Time   `json:"detected_at"`
}

// DetectionRule defines a rule for anomaly detection
type DetectionRule struct {
	Type      AnomalyType `json:"type"`
	Threshold time.Duration `json:"threshold"`
	Description string    `json:"description"`
}

// Detector is the anomaly detection engine
type Detector struct {
	rules []DetectionRule
}

// NewDetector creates a new anomaly detector
func NewDetector() *Detector {
	return &Detector{
		rules: []DetectionRule{
			{Type: AnomalySkipNumber, Description: "Node ID sequence not continuous"},
			{Type: AnomalyTimeBacktrack, Description: "Node timestamp earlier than parent"},
			{Type: AnomalyTimeout, Threshold: 2 * time.Hour, Description: "Node interval exceeds threshold"},
		},
	}
}

// DetectSkipNumber detects sequence skip anomalies
func (d *Detector) DetectSkipNumber(nodes []*dag.TimelineNode) []Anomaly {
	anomalies := make([]Anomaly, 0)
	if len(nodes) < 2 {
		return anomalies
	}

	for i := 1; i < len(nodes); i++ {
		// Check if parent is actually the previous node
		if len(nodes[i].ParentIDs) > 0 && nodes[i].ParentIDs[0] != nodes[i-1].ID {
			anomalies = append(anomalies, Anomaly{
				ID:          fmt.Sprintf("skip-%d", i),
				SpecimenID:  nodes[i].SpecimenID,
				Type:        AnomalySkipNumber,
				NodeID:      nodes[i].ID,
				Description: fmt.Sprintf("Node %s has unexpected parent %v, expected %s", nodes[i].ID, nodes[i].ParentIDs, nodes[i-1].ID),
				DetectedAt:  time.Now(),
			})
		}
	}
	return anomalies
}

// DetectTimeBacktrack detects time backtrack anomalies
func (d *Detector) DetectTimeBacktrack(nodes []*dag.TimelineNode) []Anomaly {
	anomalies := make([]Anomaly, 0)
	if len(nodes) < 2 {
		return anomalies
	}

	for i := 1; i < len(nodes); i++ {
		if nodes[i].Timestamp.Before(nodes[i-1].Timestamp) {
			anomalies = append(anomalies, Anomaly{
				ID:          fmt.Sprintf("backtrack-%d", i),
				SpecimenID:  nodes[i].SpecimenID,
				Type:        AnomalyTimeBacktrack,
				NodeID:      nodes[i].ID,
				Description: fmt.Sprintf("Node %s timestamp %v is before parent %s timestamp %v", nodes[i].ID, nodes[i].Timestamp, nodes[i-1].ID, nodes[i-1].Timestamp),
				DetectedAt:  time.Now(),
			})
		}
	}
	return anomalies
}

// DetectTimeout detects timeout anomalies
func (d *Detector) DetectTimeout(nodes []*dag.TimelineNode) []Anomaly {
	anomalies := make([]Anomaly, 0)
	if len(nodes) < 2 {
		return anomalies
	}

	for _, rule := range d.rules {
		if rule.Type != AnomalyTimeout {
			continue
		}
		threshold := rule.Threshold
		if threshold == 0 {
			threshold = 2 * time.Hour
		}

		for i := 1; i < len(nodes); i++ {
			interval := nodes[i].Timestamp.Sub(nodes[i-1].Timestamp)
			if interval > threshold {
				anomalies = append(anomalies, Anomaly{
					ID:          fmt.Sprintf("timeout-%d", i),
					SpecimenID:  nodes[i].SpecimenID,
					Type:        AnomalyTimeout,
					NodeID:      nodes[i].ID,
					Description: fmt.Sprintf("Interval between %s and %s is %v, exceeds threshold %v", nodes[i-1].ID, nodes[i].ID, interval, threshold),
					DetectedAt:  time.Now(),
				})
			}
		}
	}
	return anomalies
}

// DetectAll runs all detection rules
func (d *Detector) DetectAll(nodes []*dag.TimelineNode) []Anomaly {
	anomalies := make([]Anomaly, 0)
	anomalies = append(anomalies, d.DetectSkipNumber(nodes)...)
	anomalies = append(anomalies, d.DetectTimeBacktrack(nodes)...)
	anomalies = append(anomalies, d.DetectTimeout(nodes)...)
	return anomalies
}

// GenerateReport generates a human-readable anomaly report
func (d *Detector) GenerateReport(anomalies []Anomaly) string {
	if len(anomalies) == 0 {
		return "No anomalies detected"
	}
	report := fmt.Sprintf("Detected %d anomalies:\n", len(anomalies))
	for _, a := range anomalies {
		report += fmt.Sprintf("- [%s] %s: %s\n", a.Type, a.NodeID, a.Description)
	}
	return report
}