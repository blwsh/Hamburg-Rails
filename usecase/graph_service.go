package usecase

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"hh-rail/domain"
	"hh-rail/lib/logger"
)

// GraphService provides methods to manage and query a graph of nodes of type T.
type GraphService[T comparable] struct {
	graph  domain.Graph[T]
	parser domain.NodeParser[T]
	logger logger.Logger
	mu     sync.RWMutex
}

func NewGraphService[T comparable](parser domain.NodeParser[T], l logger.Logger) *GraphService[T] {
	return &GraphService[T]{
		graph:  domain.NewAdjacencyListGraph[T](),
		parser: parser,
		logger: l,
	}
}

// UpdateGraph updates the graph based on the provided input string.
// The input string should be in the format "AB5, BC4, CD8", where each token represents an edge.
// It returns an error if the input is invalid or contains duplicate edges.
func (s *GraphService[T]) UpdateGraph(input string) error {
	newGraph := domain.NewAdjacencyListGraph[T]()
	tokens := strings.Split(input, ",") // edges are comma-separated
	seenEdges := make(map[string]bool)  // to track duplicate edges

	// Parse each token and add edges to the new graph
	for _, token := range tokens {
		token = strings.TrimSpace(token)
		if len(token) < 3 {
			return fmt.Errorf("invalid token: %s", token)
		}

		// Extract from, to, and distance
		fromCode := token[0:1]
		toCode := token[1:2]
		distStr := token[2:]

		// Parse nodes

		from, err := s.parser.Parse(fromCode)
		if err != nil {
			return fmt.Errorf("invalid from node: %s, err: %v", fromCode, err)
		}

		to, err := s.parser.Parse(toCode)
		if err != nil {
			return fmt.Errorf("invalid to node: %s, err: %v", toCode, err)
		}

		// Parse distance

		var dist int
		_, err = fmt.Sscanf(distStr, "%d", &dist)
		if err != nil {
			return fmt.Errorf("invalid distance in token %s: %v", token, err)
		}
		if dist <= 0 {
			return fmt.Errorf("distance must be positive: %d", dist)
		}

		edgeKey := fromCode + "->" + toCode

		// Check for duplicate edges
		if seenEdges[edgeKey] {
			return fmt.Errorf("duplicate edge: %s", edgeKey)
		}

		// Add edge to the new graph if not duplicate
		seenEdges[edgeKey] = true
		newGraph.AddEdge(from, to, domain.Distance(dist))
	}

	// Replace the old graph with the new one
	s.mu.Lock()
	defer s.mu.Unlock()
	s.graph = newGraph

	return nil
}

// GetGraphInfo returns a string representation of all edges in the graph and the total number of nodes.
func (s *GraphService[T]) GetGraphInfo() (string, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := s.graph.GetNodes()
	var edges []string
	for _, from := range nodes {
		neighbors := s.graph.GetNeighbors(from)
		for _, edge := range neighbors {
			edges = append(edges, fmt.Sprintf("%s%s%d", s.parser.Format(edge.From), s.parser.Format(edge.To), edge.Dist))
		}
	}

	return strings.Join(edges, ", "), len(nodes)
}

// ComputeDistance calculates the total distance of the given path.
func (s *GraphService[T]) ComputeDistance(path []string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	domainPath := make([]T, len(path))
	for i, p := range path {
		node, err := s.parser.Parse(p)
		if err != nil {
			return 0, fmt.Errorf("invalid node name: %s", p)
		}
		domainPath[i] = node
	}

	dist, err := domain.ComputeRouteDistance(s.graph, domainPath)
	if err != nil {
		return 0, err
	}

	return int(dist), nil
}

// CountTripsByStops counts the number of trips from 'from' to 'to' with stops between minStops and maxStops.
func (s *GraphService[T]) CountTripsByStops(from, to string, minStops, maxStops int) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, errF := s.parser.Parse(from)
	t, errT := s.parser.Parse(to)
	if errF != nil || errT != nil {
		return 0
	}

	return domain.CountTripsByStops(s.graph, f, t, minStops, maxStops)
}

// CountTripsByDistance counts the number of trips from 'from' to 'to' with a distance less than maxDist.
func (s *GraphService[T]) CountTripsByDistance(from, to string, maxDist int) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, errF := s.parser.Parse(from)
	t, errT := s.parser.Parse(to)
	if errF != nil || errT != nil {
		return 0
	}

	return domain.CountTripsByDistance(s.graph, f, t, domain.Distance(maxDist))
}

// ShortestPath finds the shortest path from 'from' to 'to' and returns its distance and the path taken.
func (s *GraphService[T]) ShortestPath(from, to string) (int, []string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, errF := s.parser.Parse(from)
	t, errT := s.parser.Parse(to)
	if errF != nil || errT != nil {
		return 0, nil, fmt.Errorf("invalid node name")
	}

	path, err := domain.ShortestPath(s.graph, f, t)
	if err != nil {
		return 0, nil, err
	}

	resPath := make([]string, len(path.Nodes))
	for i, node := range path.Nodes {
		resPath[i] = s.parser.Format(node)
	}
	return int(path.Distance), resPath, nil
}

type RouteResult struct {
	Path     []string `json:"path"`
	Distance int      `json:"distance"`
}

// SearchRoutes finds all routes from 'from' to 'to' that satisfy the given constraints, returning up to 'limit' results.
func (s *GraphService[T]) SearchRoutes(from, to string, constraints domain.SearchConstraints, limit int) []RouteResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f, errF := s.parser.Parse(from)
	t, errT := s.parser.Parse(to)
	if errF != nil || errT != nil {
		return nil
	}

	paths := domain.SearchRoutes(s.graph, f, t, constraints)

	var results []RouteResult
	for _, p := range paths {
		pStrings := make([]string, len(p.Nodes))
		for i, node := range p.Nodes {
			pStrings[i] = s.parser.Format(node)
		}
		results = append(results, RouteResult{
			Path:     pStrings,
			Distance: int(p.Distance),
		})
	}

	// Sort results by distance, then lexicographically
	sort.Slice(results, func(i, j int) bool {
		if results[i].Distance != results[j].Distance {
			return results[i].Distance < results[j].Distance
		}
		return strings.Join(results[i].Path, "") < strings.Join(results[j].Path, "")
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results
}
