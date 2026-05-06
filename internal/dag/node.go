package dag

import (
	"encoding/json"
	"fmt"
	"time"
)

// NodeType represents the type of timeline node
type NodeType string

const (
	NodeSampling  NodeType = "sampling"
	NodeTransit   NodeType = "transit"
	NodeReceive   NodeType = "receive"
	NodeInspect   NodeType = "inspect"
	NodeAuthorize NodeType = "authorize"
)

// TimelineNode represents a node in the timeline DAG
type TimelineNode struct {
	ID          string     `json:"id"`
	SpecimenID  string     `json:"specimen_id"`
	NodeType    NodeType   `json:"node_type"`
	Timestamp   time.Time  `json:"timestamp"`
	ParentIDs   []string   `json:"parent_ids"`
	Data        []byte      `json:"data,omitempty"`
}

// NewNode creates a new timeline node
func NewNode(id, specimenID string, nodeType NodeType, timestamp time.Time) *TimelineNode {
	return &TimelineNode{
		ID:         id,
		SpecimenID: specimenID,
		NodeType:   nodeType,
		Timestamp:  timestamp,
		ParentIDs:  make([]string, 0),
	}
}

// AddParent adds a parent node ID
func (n *TimelineNode) AddParent(parentID string) {
	n.ParentIDs = append(n.ParentIDs, parentID)
}

// GetChildren returns the parent IDs (for traversal)
func (n *TimelineNode) GetChildren() []string {
	return n.ParentIDs
}

// ToJSON serializes the node to JSON
func (n *TimelineNode) ToJSON() ([]byte, error) {
	return json.Marshal(n)
}

// String returns a string representation
func (n *TimelineNode) String() string {
	return fmt.Sprintf("Node{%s %s %s}", n.ID, n.SpecimenID, n.NodeType)
}