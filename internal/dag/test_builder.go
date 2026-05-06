package dag

import (
	"testing"
	"time"
)

func TestNewDAGBuilder(t *testing.T) {
	builder := NewDAGBuilder()
	if builder == nil {
		t.Fatal("NewDAGBuilder returned nil")
	}
	if builder.nodes == nil {
		t.Error("nodes map not initialized")
	}
	if builder.specimens == nil {
		t.Error("specimens map not initialized")
	}
}

func TestDAGBuilder_AddNode(t *testing.T) {
	builder := NewDAGBuilder()

	node1 := NewNode("node1", "specimen1", NodeSampling, time.Now())
	err := builder.AddNode(node1)
	if err != nil {
		t.Fatalf("AddNode failed: %v", err)
	}

	// Test duplicate node
	err = builder.AddNode(node1)
	if err == nil {
		t.Error("expected error for duplicate node, got nil")
	}

	// Test adding another node for same specimen
	node2 := NewNode("node2", "specimen1", NodeTransit, time.Now().Add(time.Hour))
	err = builder.AddNode(node2)
	if err != nil {
		t.Fatalf("AddNode for second node failed: %v", err)
	}

	// Verify nodes stored
	if len(builder.nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(builder.nodes))
	}
	if len(builder.specimens["specimen1"]) != 2 {
		t.Errorf("expected 2 nodes for specimen1, got %d", len(builder.specimens["specimen1"]))
	}
}

func TestDAGBuilder_Build(t *testing.T) {
	builder := NewDAGBuilder()

	// Create nodes with increasing timestamps
	t1 := time.Now()
	t2 := t1.Add(time.Hour)
	t3 := t2.Add(time.Hour)

	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t2)
	node3 := NewNode("node3", "specimen1", NodeReceive, t3)

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.AddNode(node3)

	err := builder.Build()
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Verify parent links were created
	if len(node2.ParentIDs) != 1 || node2.ParentIDs[0] != "node1" {
		t.Errorf("node2 should have node1 as parent, got %v", node2.ParentIDs)
	}
	if len(node3.ParentIDs) != 1 || node3.ParentIDs[0] != "node2" {
		t.Errorf("node3 should have node2 as parent, got %v", node3.ParentIDs)
	}
}

func TestDAGBuilder_Build_SingleNode(t *testing.T) {
	builder := NewDAGBuilder()

	node := NewNode("node1", "specimen1", NodeSampling, time.Now())
	builder.AddNode(node)

	err := builder.Build()
	if err != nil {
		t.Fatalf("Build failed for single node: %v", err)
	}
}

func TestDAGBuilder_Build_NoNodes(t *testing.T) {
	builder := NewDAGBuilder()
	err := builder.Build()
	if err != nil {
		t.Fatalf("Build failed for empty graph: %v", err)
	}
}

func TestDAGBuilder_TopologicalSort(t *testing.T) {
	builder := NewDAGBuilder()

	t1 := time.Now()
	t2 := t1.Add(time.Hour)
	t3 := t2.Add(time.Hour)

	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t2)
	node3 := NewNode("node3", "specimen1", NodeReceive, t3)

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.AddNode(node3)
	builder.Build()

	sorted, err := builder.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(sorted) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(sorted))
	}

	// Verify order: node1 before node2 before node3
	pos := make(map[string]int)
	for i, n := range sorted {
		pos[n.ID] = i
	}
	if pos["node1"] >= pos["node2"] {
		t.Error("node1 should come before node2")
	}
	if pos["node2"] >= pos["node3"] {
		t.Error("node2 should come before node3")
	}
}

func TestDAGBuilder_TopologicalSort_CycleDetection(t *testing.T) {
	builder := NewDAGBuilder()

	// Create a cycle: node1 -> node2 -> node3 -> node1
	t1 := time.Now()
	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t1.Add(time.Hour))
	node3 := NewNode("node3", "specimen1", NodeReceive, t1.Add(2*time.Hour))

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.AddNode(node3)

	// Manually create cycle
	node1.AddParent("node3")
	node3.AddParent("node2")
	node2.AddParent("node1")

	_, err := builder.TopologicalSort()
	if err == nil {
		t.Error("expected error for cycle, got nil")
	}
}

func TestDAGBuilder_DetectCycles(t *testing.T) {
	builder := NewDAGBuilder()

	// Test acyclic graph
	t1 := time.Now()
	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t1.Add(time.Hour))

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.Build()

	if builder.DetectCycles() {
		t.Error("DetectCycles should return false for acyclic graph")
	}
}

func TestDAGBuilder_DetectCycles_WithCycle(t *testing.T) {
	builder := NewDAGBuilder()

	t1 := time.Now()
	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t1.Add(time.Hour))

	builder.AddNode(node1)
	builder.AddNode(node2)

	// Create cycle manually
	node1.AddParent("node2")
	node2.AddParent("node1")

	if !builder.DetectCycles() {
		t.Error("DetectCycles should return true when cycle exists")
	}
}

func TestDAGBuilder_FindPath(t *testing.T) {
	builder := NewDAGBuilder()

	t1 := time.Now()
	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t1.Add(time.Hour))
	node3 := NewNode("node3", "specimen1", NodeReceive, t1.Add(2*time.Hour))

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.AddNode(node3)
	builder.Build()

	path, err := builder.FindPath("node1", "node3")
	if err != nil {
		t.Fatalf("FindPath failed: %v", err)
	}

	if len(path) < 2 {
		t.Fatalf("expected path length >= 2, got %d", len(path))
	}
	if path[0] != "node1" {
		t.Errorf("path should start with node1, got %s", path[0])
	}
	if path[len(path)-1] != "node3" {
		t.Errorf("path should end with node3, got %s", path[len(path)-1])
	}
}

func TestDAGBuilder_FindPath_NotFound(t *testing.T) {
	builder := NewDAGBuilder()

	node1 := NewNode("node1", "specimen1", NodeSampling, time.Now())
	builder.AddNode(node1)

	_, err := builder.FindPath("node1", "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent end node")
	}

	_, err = builder.FindPath("nonexistent", "node1")
	if err == nil {
		t.Error("expected error for nonexistent start node")
	}
}

func TestDAGBuilder_GetNode(t *testing.T) {
	builder := NewDAGBuilder()

	node := NewNode("node1", "specimen1", NodeSampling, time.Now())
	builder.AddNode(node)

	retrieved, ok := builder.GetNode("node1")
	if !ok {
		t.Fatal("GetNode returned false for existing node")
	}
	if retrieved.ID != node.ID {
		t.Errorf("expected node ID %s, got %s", node.ID, retrieved.ID)
	}

	_, ok = builder.GetNode("nonexistent")
	if ok {
		t.Error("GetNode should return false for nonexistent node")
	}
}

func TestDAGBuilder_GetNodesBySpecimen(t *testing.T) {
	builder := NewDAGBuilder()

	t1 := time.Now()
	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t1.Add(time.Hour))
	node3 := NewNode("node3", "specimen2", NodeReceive, t1.Add(2*time.Hour))

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.AddNode(node3)

	spec1Nodes := builder.GetNodesBySpecimen("specimen1")
	if len(spec1Nodes) != 2 {
		t.Errorf("expected 2 nodes for specimen1, got %d", len(spec1Nodes))
	}

	spec2Nodes := builder.GetNodesBySpecimen("specimen2")
	if len(spec2Nodes) != 1 {
		t.Errorf("expected 1 node for specimen2, got %d", len(spec2Nodes))
	}

	emptyNodes := builder.GetNodesBySpecimen("nonexistent")
	if len(emptyNodes) != 0 {
		t.Errorf("expected 0 nodes for nonexistent specimen, got %d", len(emptyNodes))
	}
}

func TestDAGBuilder_MultipleSpecimens(t *testing.T) {
	builder := NewDAGBuilder()

	t1 := time.Now()
	// Specimen 1
	node1 := NewNode("node1", "specimen1", NodeSampling, t1)
	node2 := NewNode("node2", "specimen1", NodeTransit, t1.Add(time.Hour))
	// Specimen 2
	node3 := NewNode("node3", "specimen2", NodeSampling, t1.Add(30*time.Minute))

	builder.AddNode(node1)
	builder.AddNode(node2)
	builder.AddNode(node3)
	builder.Build()

	// Verify each specimen has its own chain
	if len(node2.ParentIDs) != 1 || node2.ParentIDs[0] != "node1" {
		t.Errorf("specimen1 chain broken")
	}
	if len(node3.ParentIDs) != 0 {
		t.Errorf("specimen2 should have no parents (first node)")
	}

	// Topological sort should include all nodes
	sorted, err := builder.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}
	if len(sorted) != 3 {
		t.Errorf("expected 3 total nodes, got %d", len(sorted))
	}
}