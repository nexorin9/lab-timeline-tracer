package dag

import (
	"container/list"
	"fmt"
	"sort"
	"time"
)

// DAGBuilder builds a Directed Acyclic Graph from timeline nodes
type DAGBuilder struct {
	nodes    map[string]*TimelineNode
	specimens map[string][]*TimelineNode
}

// NewDAGBuilder creates a new DAG builder
func NewDAGBuilder() *DAGBuilder {
	return &DAGBuilder{
		nodes:     make(map[string]*TimelineNode),
		specimens: make(map[string][]*TimelineNode),
	}
}

// AddNode adds a node to the DAG
func (b *DAGBuilder) AddNode(node *TimelineNode) error {
	if _, exists := b.nodes[node.ID]; exists {
		return fmt.Errorf("node %s already exists", node.ID)
	}
	b.nodes[node.ID] = node
	b.specimens[node.SpecimenID] = append(b.specimens[node.SpecimenID], node)
	return nil
}

// Build constructs the complete DAG
func (b *DAGBuilder) Build() error {
	// Link nodes by timestamp for each specimen
	for specimenID, nodes := range b.specimens {
		if err := b.linkNodes(specimenID, nodes); err != nil {
			return err
		}
	}
	return nil
}

// linkNodes connects nodes in chronological order
func (b *DAGBuilder) linkNodes(specimenID string, nodes []*TimelineNode) error {
	if len(nodes) < 2 {
		return nil
	}

	// Sort by timestamp
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Timestamp.Before(nodes[j].Timestamp)
	})

	// Link each node to its predecessor
	for i := 1; i < len(nodes); i++ {
		nodes[i].AddParent(nodes[i-1].ID)
	}
	return nil
}

// TopologicalSort returns nodes in topological order
func (b *DAGBuilder) TopologicalSort() ([]*TimelineNode, error) {
	inDegree := make(map[string]int)
	for _, node := range b.nodes {
		inDegree[node.ID] = 0
	}
	for _, node := range b.nodes {
		for _, parentID := range node.ParentIDs {
			inDegree[node.ID]++
		}
	}

	queue := list.New()
	for id, degree := range inDegree {
		if degree == 0 {
			queue.PushBack(id)
		}
	}

	result := make([]*TimelineNode, 0, len(b.nodes))
	for queue.Len() > 0 {
		id := queue.Remove(queue.Front()).(string)
		result = append(result, b.nodes[id])
		for _, node := range b.nodes {
			for _, parentID := range node.ParentIDs {
				if parentID == id {
					inDegree[node.ID]--
					if inDegree[node.ID] == 0 {
						queue.PushBack(node.ID)
					}
				}
			}
		}
	}

	if len(result) != len(b.nodes) {
		return nil, fmt.Errorf("cycle detected in DAG")
	}
	return result, nil
}

// DetectCycles checks if the graph has cycles
func (b *DAGBuilder) DetectCycles() bool {
	visited := make(map[string]bool)
	inStack := make(map[string]bool)

	var dfs func(id string) bool
	dfs = func(id string) bool {
		visited[id] = true
		inStack[id] = true
		for _, node := range b.nodes {
			for _, parentID := range node.ParentIDs {
				if parentID == id {
					if !visited[node.ID] && dfs(node.ID) {
						return true
					}
					if inStack[node.ID] {
						return true
					}
				}
			}
		}
		inStack[id] = false
		return false
	}

	for _, node := range b.nodes {
		if !visited[node.ID] && dfs(node.ID) {
			return true
		}
	}
	return false
}

// FindPath finds path between two nodes
func (b *DAGBuilder) FindPath(startID, endID string) ([]string, error) {
	if _, ok := b.nodes[startID]; !ok {
		return nil, fmt.Errorf("start node %s not found", startID)
	}
	if _, ok := b.nodes[endID]; !ok {
		return nil, fmt.Errorf("end node %s not found", endID)
	}

	visited := make(map[string]bool)
	var path []string

	var dfs func(current, target string) bool
	dfs = func(current, target string) bool {
		if current == target {
			path = append(path, current)
			return true
		}
		visited[current] = true
		path = append(path, current)
		for _, node := range b.nodes {
			for _, parentID := range node.ParentIDs {
				if parentID == current && !visited[node.ID] {
					if dfs(node.ID, target) {
						return true
					}
				}
			}
		}
		path = path[:len(path)-1]
		return false
	}

	if !dfs(startID, endID) {
		return nil, fmt.Errorf("no path found")
	}
	return path, nil
}

// GetNode returns a node by ID
func (b *DAGBuilder) GetNode(id string) (*TimelineNode, bool) {
	node, ok := b.nodes[id]
	return node, ok
}

// GetNodesBySpecimen returns all nodes for a specimen
func (b *DAGBuilder) GetNodesBySpecimen(specimenID string) []*TimelineNode {
	return b.specimens[specimenID]
}