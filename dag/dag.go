// Package dag provides a generic directed acyclic graph with topological layer extraction.
package dag

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrCycleDetected is returned when a cycle is found in the graph.
	ErrCycleDetected = errors.New("cycle detected")
	// ErrSelfLoop is returned when an edge from a node to itself is added.
	ErrSelfLoop = errors.New("self-loop")
)

// DAG is a generic directed acyclic graph.
type DAG[K comparable] struct {
	nodes map[K]bool
	edges map[K][]K // from -> []to (from depends on to)
}

// New creates an empty DAG.
func New[K comparable]() *DAG[K] {
	return &DAG[K]{
		nodes: make(map[K]bool),
		edges: make(map[K][]K),
	}
}

// AddNode adds a node to the graph. If the node already exists, this is a no-op.
func (d *DAG[K]) AddNode(k K) {
	d.nodes[k] = true
}

// AddEdge adds a directed edge from -> to, meaning "from depends on to".
// Returns ErrSelfLoop if from == to.
func (d *DAG[K]) AddEdge(from, to K) error {
	if from == to {
		return fmt.Errorf("%w: %v", ErrSelfLoop, from)
	}
	d.nodes[from] = true
	d.nodes[to] = true
	d.edges[from] = append(d.edges[from], to)
	return nil
}

// Nodes returns all nodes in the graph.
func (d *DAG[K]) Nodes() []K {
	out := make([]K, 0, len(d.nodes))
	for k := range d.nodes {
		out = append(out, k)
	}
	return out
}

// TopologicalLayers returns nodes grouped into layers using Kahn's algorithm.
// Layer 0 contains nodes with no dependencies, layer 1 contains nodes whose
// dependencies are all in layer 0, and so on.
// Returns ErrCycleDetected if the graph contains a cycle.
func (d *DAG[K]) TopologicalLayers() ([][]K, error) {
	if len(d.nodes) == 0 {
		return nil, nil
	}

	// Build indegree map: for each edge from->to, from depends on to,
	// so indegree[from] counts how many dependencies from has.
	indegree := make(map[K]int, len(d.nodes))
	for k := range d.nodes {
		indegree[k] = 0
	}
	for from, tos := range d.edges {
		indegree[from] += len(tos)
	}

	// Build reverse adjacency: to -> [froms that depend on to]
	reverse := make(map[K][]K)
	for from, tos := range d.edges {
		for _, to := range tos {
			reverse[to] = append(reverse[to], from)
		}
	}

	var layers [][]K
	processed := 0

	for {
		// Collect nodes with indegree 0
		var layer []K
		for k, deg := range indegree {
			if deg == 0 {
				layer = append(layer, k)
			}
		}
		if len(layer) == 0 {
			break
		}

		layers = append(layers, layer)
		processed += len(layer)

		// Remove this layer's nodes and update indegrees
		for _, k := range layer {
			delete(indegree, k)
			for _, dependent := range reverse[k] {
				if _, ok := indegree[dependent]; ok {
					indegree[dependent]--
				}
			}
		}
	}

	if processed < len(d.nodes) {
		// Find nodes in cycle for error message
		var cycleNodes []string
		for k := range indegree {
			cycleNodes = append(cycleNodes, fmt.Sprintf("%v", k))
		}
		return nil, fmt.Errorf("%w: nodes involved: %s", ErrCycleDetected, strings.Join(cycleNodes, ", "))
	}

	return layers, nil
}
