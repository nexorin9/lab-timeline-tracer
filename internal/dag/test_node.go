package dag

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewNode(t *testing.T) {
	ts := time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC)
	node := NewNode("node1", "spec001", NodeSampling, ts)

	if node.ID != "node1" {
		t.Errorf("expected ID 'node1', got '%s'", node.ID)
	}
	if node.SpecimenID != "spec001" {
		t.Errorf("expected SpecimenID 'spec001', got '%s'", node.SpecimenID)
	}
	if node.NodeType != NodeSampling {
		t.Errorf("expected NodeType 'sampling', got '%s'", node.NodeType)
	}
	if !node.Timestamp.Equal(ts) {
		t.Errorf("expected Timestamp %v, got %v", ts, node.Timestamp)
	}
	if node.ParentIDs == nil {
		t.Error("expected ParentIDs to be initialized, got nil")
	}
	if len(node.ParentIDs) != 0 {
		t.Errorf("expected empty ParentIDs, got %d", len(node.ParentIDs))
	}
}

func TestAddParent(t *testing.T) {
	ts := time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC)
	node := NewNode("node1", "spec001", NodeSampling, ts)

	node.AddParent("parent1")
	node.AddParent("parent2")

	if len(node.ParentIDs) != 2 {
		t.Errorf("expected 2 parent IDs, got %d", len(node.ParentIDs))
	}
	if node.ParentIDs[0] != "parent1" {
		t.Errorf("expected first parent 'parent1', got '%s'", node.ParentIDs[0])
	}
	if node.ParentIDs[1] != "parent2" {
		t.Errorf("expected second parent 'parent2', got '%s'", node.ParentIDs[1])
	}
}

func TestGetChildren(t *testing.T) {
	ts := time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC)
	node := NewNode("node1", "spec001", NodeSampling, ts)

	// GetChildren returns ParentIDs for traversal
	children := node.GetChildren()
	if children == nil {
		t.Error("expected non-nil children")
	}

	node.AddParent("parent1")
	node.AddParent("parent2")

	children = node.GetChildren()
	if len(children) != 2 {
		t.Errorf("expected 2 children, got %d", len(children))
	}
}

func TestToJSON(t *testing.T) {
	ts := time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC)
	node := NewNode("node1", "spec001", NodeSampling, ts)

	data, err := node.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	var parsed TimelineNode
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if parsed.ID != node.ID {
		t.Errorf("expected ID '%s', got '%s'", node.ID, parsed.ID)
	}
	if parsed.SpecimenID != node.SpecimenID {
		t.Errorf("expected SpecimenID '%s', got '%s'", node.SpecimenID, parsed.SpecimenID)
	}
	if parsed.NodeType != node.NodeType {
		t.Errorf("expected NodeType '%s', got '%s'", node.NodeType, parsed.NodeType)
	}
}

func TestNodeString(t *testing.T) {
	ts := time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC)
	node := NewNode("node1", "spec001", NodeSampling, ts)

	str := node.String()
	expected := "Node{node1 spec001 sampling}"
	if str != expected {
		t.Errorf("expected '%s', got '%s'", expected, str)
	}
}

func TestNodeTypeConstants(t *testing.T) {
	tests := []struct {
		nodeType NodeType
		expected string
	}{
		{NodeSampling, "sampling"},
		{NodeTransit, "transit"},
		{NodeReceive, "receive"},
		{NodeInspect, "inspect"},
		{NodeAuthorize, "authorize"},
	}

	for _, tt := range tests {
		if string(tt.nodeType) != tt.expected {
			t.Errorf("expected '%s', got '%s'", tt.expected, string(tt.nodeType))
		}
	}
}

func TestAddParentDuplicate(t *testing.T) {
	ts := time.Date(2026, 5, 7, 10, 30, 0, 0, time.UTC)
	node := NewNode("node1", "spec001", NodeSampling, ts)

	node.AddParent("parent1")
	node.AddParent("parent1") // duplicate

	if len(node.ParentIDs) != 2 {
		t.Errorf("expected 2 parent IDs (duplicates allowed), got %d", len(node.ParentIDs))
	}
}
