package dag_test

import (
	"errors"
	"sort"
	"testing"

	"github.com/handgemacht-ai/scenarigo/dag"
)

func sortLayer(layer []string) []string {
	sort.Strings(layer)
	return layer
}

func TestEmptyDAG(t *testing.T) {
	d := dag.New[string]()
	layers, err := d.TopologicalLayers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if layers != nil {
		t.Fatalf("expected nil layers, got %v", layers)
	}
}

func TestSingleNode(t *testing.T) {
	d := dag.New[string]()
	d.AddNode("A")
	layers, err := d.TopologicalLayers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(layers) != 1 {
		t.Fatalf("expected 1 layer, got %d", len(layers))
	}
	if layers[0][0] != "A" {
		t.Fatalf("expected [A], got %v", layers[0])
	}
}

func TestChain(t *testing.T) {
	// A depends on B, B depends on C
	// Layers: [[C], [B], [A]]
	d := dag.New[string]()
	if err := d.AddEdge("A", "B"); err != nil {
		t.Fatal(err)
	}
	if err := d.AddEdge("B", "C"); err != nil {
		t.Fatal(err)
	}

	layers, err := d.TopologicalLayers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(layers) != 3 {
		t.Fatalf("expected 3 layers, got %d: %v", len(layers), layers)
	}
	if layers[0][0] != "C" {
		t.Fatalf("layer 0: expected [C], got %v", layers[0])
	}
	if layers[1][0] != "B" {
		t.Fatalf("layer 1: expected [B], got %v", layers[1])
	}
	if layers[2][0] != "A" {
		t.Fatalf("layer 2: expected [A], got %v", layers[2])
	}
}

func TestDiamond(t *testing.T) {
	// A depends on B and C, both B and C depend on D
	// Layers: [[D], [B,C], [A]]
	d := dag.New[string]()
	_ = d.AddEdge("A", "B")
	_ = d.AddEdge("A", "C")
	_ = d.AddEdge("B", "D")
	_ = d.AddEdge("C", "D")

	layers, err := d.TopologicalLayers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(layers) != 3 {
		t.Fatalf("expected 3 layers, got %d: %v", len(layers), layers)
	}
	if layers[0][0] != "D" {
		t.Fatalf("layer 0: expected [D], got %v", layers[0])
	}
	sorted1 := sortLayer(layers[1])
	if sorted1[0] != "B" || sorted1[1] != "C" {
		t.Fatalf("layer 1: expected [B,C], got %v", sorted1)
	}
	if layers[2][0] != "A" {
		t.Fatalf("layer 2: expected [A], got %v", layers[2])
	}
}

func TestCycleDetection(t *testing.T) {
	d := dag.New[string]()
	_ = d.AddEdge("A", "B")
	_ = d.AddEdge("B", "A")

	_, err := d.TopologicalLayers()
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
	if !errors.Is(err, dag.ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}
}

func TestSelfLoop(t *testing.T) {
	d := dag.New[string]()
	err := d.AddEdge("A", "A")
	if err == nil {
		t.Fatal("expected self-loop error")
	}
	if !errors.Is(err, dag.ErrSelfLoop) {
		t.Fatalf("expected ErrSelfLoop, got %v", err)
	}
}

func TestParallelIndependentNodes(t *testing.T) {
	d := dag.New[string]()
	d.AddNode("A")
	d.AddNode("B")
	d.AddNode("C")

	layers, err := d.TopologicalLayers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(layers) != 1 {
		t.Fatalf("expected 1 layer, got %d", len(layers))
	}
	sorted := sortLayer(layers[0])
	if len(sorted) != 3 || sorted[0] != "A" || sorted[1] != "B" || sorted[2] != "C" {
		t.Fatalf("expected [A,B,C], got %v", sorted)
	}
}

func TestNodes(t *testing.T) {
	d := dag.New[string]()
	d.AddNode("X")
	_ = d.AddEdge("A", "B")

	nodes := d.Nodes()
	sort.Strings(nodes)
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d: %v", len(nodes), nodes)
	}
	if nodes[0] != "A" || nodes[1] != "B" || nodes[2] != "X" {
		t.Fatalf("expected [A,B,X], got %v", nodes)
	}
}

func TestThreeNodeCycle(t *testing.T) {
	d := dag.New[string]()
	_ = d.AddEdge("A", "B")
	_ = d.AddEdge("B", "C")
	_ = d.AddEdge("C", "A")

	_, err := d.TopologicalLayers()
	if !errors.Is(err, dag.ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}
}
