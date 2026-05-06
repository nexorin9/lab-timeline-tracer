package pipeline

import (
	"database/sql"
	"fmt"
	"time"

	"lab-timeline-tracer/internal/dag"
	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/parser"
	"lab-timeline-tracer/internal/store"
)

// Pipeline orchestrates the full data processing flow
type Pipeline struct {
	db          *sql.DB
	parser      *parser.Parser
	dagBuilder  *dag.DAGBuilder
	detector    *engine.Detector
	scanEventRepo store.ScanEventRepository
	anomalyRepo   store.AnomalyRepository
}

// NewPipeline creates a new pipeline
func NewPipeline(db *sql.DB) *Pipeline {
	return &Pipeline{
		db:            db,
		parser:        nil,
		dagBuilder:    dag.NewDAGBuilder(),
		detector:      engine.NewDetector(),
		scanEventRepo: store.NewScanEventRepo(db),
		anomalyRepo:   store.NewAnomalyRepo(db),
	}
}

// Result holds processing results
type Result struct {
	SpecimenID string
	Nodes      []*dag.TimelineNode
	Anomalies  []engine.Anomaly
	Error      error
}

// RunFromCSV loads data from CSV and processes it
func (p *Pipeline) RunFromCSV(csvFile string) ([]Result, error) {
	events, err := parser.ParseCSV(csvFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}
	return p.processEvents(events)
}

// RunFromJSON loads data from JSON and processes it
func (p *Pipeline) RunFromJSON(jsonFile string) ([]Result, error) {
	events, err := parser.ParseJSON(jsonFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return p.processEvents(events)
}

// ProcessSingleSpecimen processes events for a single specimen
func (p *Pipeline) ProcessSingleSpecimen(events []parser.ScanEvent) (*Result, error) {
	// Group by specimen
	specimenEvents := make(map[string][]*parser.ScanEvent)
	for i := range events {
		evt := &events[i]
		specimenEvents[evt.SpecimenID] = append(specimenEvents[evt.SpecimenID], evt)
	}

	results := make([]Result, 0)
	for specimenID, evts := range specimenEvents {
		nodes := p.buildDAG(specimenID, evts)
		anomalies := p.detector.DetectAll(nodes)
		results = append(results, Result{
			SpecimenID: specimenID,
			Nodes:      nodes,
			Anomalies:  anomalies,
		})
	}
	return &results[0], nil
}

// GetResults returns processing results
func (p *Pipeline) GetResults() []Result {
	return nil
}

func (p *Pipeline) processEvents(events []parser.ScanEvent) ([]Result, error) {
	// Group by specimen
	specimenEvents := make(map[string][]*parser.ScanEvent)
	for _, e := range events {
		evt := e // create a copy to get a stable pointer
		specimenEvents[e.SpecimenID] = append(specimenEvents[e.SpecimenID], &evt)
	}

	results := make([]Result, 0)
	for specimenID, evts := range specimenEvents {
		// Convert to timeline nodes
		nodes := p.buildDAG(specimenID, evts)

		// Detect anomalies
		anomalies := p.detector.DetectAll(nodes)

		// Store anomalies
		for _, a := range anomalies {
			if err := p.anomalyRepo.Insert(&a); err != nil {
				// Log but continue
			}
		}

		results = append(results, Result{
			SpecimenID: specimenID,
			Nodes:      nodes,
			Anomalies:  anomalies,
		})
	}

	return results, nil
}

func (p *Pipeline) buildDAG(specimenID string, events []*parser.ScanEvent) []*dag.TimelineNode {
	builder := dag.NewDAGBuilder()

	// Create nodes from events
	for i, e := range events {
		nodeType := parser.ClassifyEvent(e.EventType)
		node := dag.NewNode(
			fmt.Sprintf("%s-node-%d", specimenID, i),
			specimenID,
			nodeType,
			e.Timestamp,
		)
		builder.AddNode(node)
	}

	// Build DAG
	builder.Build()

	// Get sorted nodes
	nodes, _ := builder.TopologicalSort()
	return nodes
}

// Stats holds pipeline statistics
type Stats struct {
	TotalSpecimens  int
	TotalNodes     int
	TotalAnomalies int
}

// GetStats returns pipeline statistics
func (p *Pipeline) GetStats() (*Stats, error) {
	events, err := p.scanEventRepo.FindAll()
	if err != nil {
		return nil, err
	}

	anomalies, err := p.anomalyRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Count unique specimens
	specimens := make(map[string]bool)
	for _, e := range events {
		specimens[e.SpecimenID] = true
	}

	return &Stats{
		TotalSpecimens:  len(specimens),
		TotalNodes:     len(events),
		TotalAnomalies: len(anomalies),
	}, nil
}

// Parser is a placeholder for the parser
type Parser struct{}

// ParseScanEvents parses scan events
func ParseScanEvents(data []byte) ([]*parser.ScanEvent, error) {
	return nil, nil
}

// RunDemo runs a demonstration of the pipeline
func (p *Pipeline) RunDemo() error {
	// Create demo data
	demoEvents := []parser.ScanEvent{
		{SpecimenID: "DEMO-001", EventType: "sampling", Timestamp: time.Now().Add(-4 * time.Hour), Operator: "op1", Location: "nurse-station"},
		{SpecimenID: "DEMO-001", EventType: "transit", Timestamp: time.Now().Add(-3 * time.Hour), Operator: "op2", Location: "lab"},
		{SpecimenID: "DEMO-001", EventType: "receive", Timestamp: time.Now().Add(-2 * time.Hour), Operator: "op3", Location: "lab"},
		{SpecimenID: "DEMO-001", EventType: "inspect", Timestamp: time.Now().Add(-1 * time.Hour), Operator: "op4", Location: "lab"},
		{SpecimenID: "DEMO-001", EventType: "authorize", Timestamp: time.Now(), Operator: "op5", Location: "lab"},
	}

	results, err := p.processEvents(demoEvents)
	if err != nil {
		return err
	}

	for _, r := range results {
		fmt.Printf("Specimen: %s, Anomalies: %d\n", r.SpecimenID, len(r.Anomalies))
	}
	return nil
}