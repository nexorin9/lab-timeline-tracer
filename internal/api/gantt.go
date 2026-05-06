package api

import (
	"encoding/json"
	"strconv"
	"time"

	"lab-timeline-tracer/internal/parser"
)

// GanttNode represents a node in the gantt chart
type GanttNode struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Status    string    `json:"status"`
	Type      string    `json:"type"`
	Label     string    `json:"label,omitempty"`
	Tooltip   string    `json:"tooltip,omitempty"`
	Color     string    `json:"color,omitempty"`
	DurationM int       `json:"duration_minutes,omitempty"`
}

// GanttData holds the complete gantt chart data for a specimen
type GanttData struct {
	SpecimenID   string       `json:"specimen_id"`
	PatientID    string       `json:"patient_id,omitempty"`
	PatientName string       `json:"patient_name,omitempty"`
	TestType    string       `json:"test_type,omitempty"`
	Nodes       []GanttNode  `json:"nodes"`
	TotalTime   int          `json:"total_time_minutes"`
	StartTime   time.Time    `json:"start_time"`
	EndTime     time.Time    `json:"end_time"`
	Anomalies   []string     `json:"anomalies,omitempty"`
}

// GenerateGanttData generates gantt chart data from scan events
func GenerateGanttData(specimenID string, events []*parser.ScanEvent) GanttData {
	gantt := GanttData{
		SpecimenID: specimenID,
		Nodes:      make([]GanttNode, 0, len(events)),
	}

	if len(events) == 0 {
		return gantt
	}

	// Sort events by timestamp
	sorted := make([]*parser.ScanEvent, len(events))
	copy(sorted, events)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Timestamp.Before(sorted[i].Timestamp) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	// Determine start and end times
	gantt.StartTime = sorted[0].Timestamp
	gantt.EndTime = sorted[len(sorted)-1].Timestamp

	// Calculate total time
	gantt.TotalTime = int(gantt.EndTime.Sub(gantt.StartTime).Minutes())

	// Node type to display name mapping
	typeNames := map[string]string{
		"sampling":  "采样",
		"transit":   "回送",
		"receive":   "签收",
		"inspect":   "审核",
		"authorize": "授权",
	}

	// Node type to color mapping
	typeColors := map[string]string{
		"sampling":  "#4CAF50", // Green
		"transit":   "#2196F3", // Blue
		"receive":   "#FF9800", // Orange
		"inspect":   "#9C27B0", // Purple
		"authorize": "#F44336", // Red
	}

	// Build gantt nodes
	for i, e := range sorted {
		name := typeNames[e.EventType]
		if name == "" {
			name = e.EventType
		}

		// Calculate end time (start time of next event or same as start for single event)
		endTime := e.Timestamp.Add(5 * time.Minute) // Default 5 min duration
		if i < len(sorted)-1 {
			endTime = sorted[i+1].Timestamp
		}

		status := "completed"
		if e.EventType == "transit" {
			status = "in_transit"
		}

		duration := int(endTime.Sub(e.Timestamp).Minutes())

		node := GanttNode{
			ID:           i + 1,
			Name:         name,
			Start:        e.Timestamp,
			End:          endTime,
			Status:       status,
			Type:         e.EventType,
			Label:        name,
			Tooltip:      buildTooltip(e, duration),
			Color:        typeColors[e.EventType],
			DurationM:    duration,
		}
		gantt.Nodes = append(gantt.Nodes, node)
	}

	return gantt
}

// buildTooltip creates tooltip text for a gantt node
func buildTooltip(e *parser.ScanEvent, duration int) string {
	return e.EventType + " - " +
		e.Timestamp.Format("2006-01-02 15:04:05") +
		" (" + strconv.Itoa(duration) + "分钟)"
}

// ExportGanttJSON exports gantt data as JSON bytes
func ExportGanttJSON(data GanttData) ([]byte, error) {
	return json.MarshalIndent(data, "", "  ")
}