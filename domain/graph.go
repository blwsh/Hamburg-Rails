package domain

import (
	"errors"
)

var (
	ErrNoSuchRoute = errors.New("NO SUCH ROUTE")
)

// Graph represents a directed graph where nodes are of type T and edges have distances.
type Graph[T comparable] interface {
	AddEdge(from, to T, dist Distance)   // Adds a directed edge from 'from' to 'to' with the given distance.
	GetEdge(from, to T) (Distance, bool) // Retrieves the distance of the edge from 'from' to 'to'. Returns false if no such edge exists.
	GetNeighbors(from T) []Edge[T]       // Retrieves all outgoing edges from the 'from' node.
	GetNodes() []T                       // Retrieves all nodes in the graph.
}

// NodeParser defines how to parse a node from a string and format it back.
type NodeParser[T comparable] interface {
	Parse(s string) (T, error)
	Format(node T) string
}

type AdjacencyListGraph[T comparable] struct {
	edges map[T]map[T]Distance // from -> to -> distance
}

func NewAdjacencyListGraph[T comparable]() *AdjacencyListGraph[T] {
	return &AdjacencyListGraph[T]{
		edges: make(map[T]map[T]Distance),
	}
}

func (g *AdjacencyListGraph[T]) AddEdge(from, to T, dist Distance) {
	// Initialize the map for the 'from' node if it doesn't exist
	if _, ok := g.edges[from]; !ok {
		g.edges[from] = make(map[T]Distance)
	}

	// Add the edge from 'from' to 'to' with the given distance
	g.edges[from][to] = dist

	// Ensure the 'to' node is also in the map even if it has no outgoing edges
	if _, ok := g.edges[to]; !ok {
		g.edges[to] = make(map[T]Distance)
	}
}

func (g *AdjacencyListGraph[T]) GetEdge(from, to T) (Distance, bool) {
	// Check if there are neighbors for the 'from' node
	if neighbors, ok := g.edges[from]; ok {
		dist, ok := neighbors[to]
		return dist, ok
	}

	// If the 'from' node has no neighbors, return false
	return 0, false
}

func (g *AdjacencyListGraph[T]) GetNeighbors(from T) []Edge[T] {
	// Retrieve the neighbors for the 'from' node
	neighbors, ok := g.edges[from]
	if !ok {
		return nil
	}

	// Convert the map of neighbors to a slice of Edge[T]
	res := make([]Edge[T], 0, len(neighbors))
	for to, dist := range neighbors {
		res = append(res, Edge[T]{From: from, To: to, Dist: dist})
	}

	return res
}

func (g *AdjacencyListGraph[T]) GetNodes() []T {
	nodes := make([]T, 0, len(g.edges))
	for town := range g.edges {
		nodes = append(nodes, town)
	}

	return nodes
}
