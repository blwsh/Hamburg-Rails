package domain

import (
	"testing"
)

func TestSampleCases(t *testing.T) {
	g := NewAdjacencyListGraph[Town]()
	// AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7
	g.AddEdge("A", "B", 5)
	g.AddEdge("B", "C", 4)
	g.AddEdge("C", "D", 8)
	g.AddEdge("D", "C", 8)
	g.AddEdge("D", "E", 6)
	g.AddEdge("A", "D", 5)
	g.AddEdge("C", "E", 2)
	g.AddEdge("E", "B", 3)
	g.AddEdge("A", "E", 7)

	t.Run("Distance A-B-C", func(t *testing.T) {
		dist, err := ComputeRouteDistance(g, []Town{"A", "B", "C"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dist != 9 {
			t.Errorf("expected 9, got %v", dist)
		}
	})

	t.Run("Distance A-D", func(t *testing.T) {
		dist, err := ComputeRouteDistance(g, []Town{"A", "D"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dist != 5 {
			t.Errorf("expected 5, got %v", dist)
		}
	})

	t.Run("Distance A-D-C", func(t *testing.T) {
		dist, err := ComputeRouteDistance(g, []Town{"A", "D", "C"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dist != 13 {
			t.Errorf("expected 13, got %v", dist)
		}
	})

	t.Run("Distance A-E-B-C-D", func(t *testing.T) {
		dist, err := ComputeRouteDistance(g, []Town{"A", "E", "B", "C", "D"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dist != 22 {
			t.Errorf("expected 22, got %v", dist)
		}
	})

	t.Run("Distance A-E-D", func(t *testing.T) {
		_, err := ComputeRouteDistance(g, []Town{"A", "E", "D"})
		if err != ErrNoSuchRoute {
			t.Errorf("expected ErrNoSuchRoute, got %v", err)
		}
	})

	t.Run("Trips C-C max 3 stops", func(t *testing.T) {
		count := CountTripsByStops(g, "C", "C", 1, 3)
		if count != 2 {
			t.Errorf("expected 2, got %d", count)
		}
	})

	t.Run("Trips A-C exactly 4 stops", func(t *testing.T) {
		count := CountTripsByStops(g, "A", "C", 4, 4)
		if count != 3 {
			t.Errorf("expected 3, got %d", count)
		}
	})

	t.Run("Shortest A-C", func(t *testing.T) {
		path, err := ShortestPath(g, "A", "C")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if path.Distance != 9 {
			t.Errorf("expected distance 9, got %v", path.Distance)
		}
	})

	t.Run("Shortest B-B", func(t *testing.T) {
		path, err := ShortestPath(g, "B", "B")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if path.Distance != 9 {
			t.Errorf("expected distance 9, got %v", path.Distance)
		}
	})

	t.Run("Trips C-C distance < 30", func(t *testing.T) {
		count := CountTripsByDistance(g, "C", "C", 30)
		if count != 7 {
			t.Errorf("expected 7, got %d", count)
		}
	})
}
