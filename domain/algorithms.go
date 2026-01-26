package domain

import (
	"container/heap"
	"fmt"
)

type item[T comparable] struct {
	node     T
	distance Distance
	path     []T
}

// priorityQueue implements a min-heap for Dijkstra's algorithm.
type priorityQueue[T comparable] []*item[T]

// Len returns the length of the priority queue.
func (pq priorityQueue[T]) Len() int { return len(pq) }

// Less compares two items in the priority queue.
func (pq priorityQueue[T]) Less(i, j int) bool {
	if pq[i].distance != pq[j].distance {
		return pq[i].distance < pq[j].distance
	}

	// Tie-breaker: prefer shorter paths
	if len(pq[i].path) != len(pq[j].path) {
		return len(pq[i].path) < len(pq[j].path)
	}

	// Tie-breaker: lexicographical order of nodes in path
	for k := range pq[i].path {
		si, sj := fmt.Sprintf("%v", pq[i].path[k]), fmt.Sprintf("%v", pq[j].path[k])
		if si != sj {
			return si < sj
		}
	}
	return false
}

// Swap swaps two items in the priority queue.
func (pq priorityQueue[T]) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

// Push adds an item to the priority queue.
func (pq *priorityQueue[T]) Push(x interface{}) {
	*pq = append(*pq, x.(*item[T]))
}

// Pop removes and returns the item with the highest priority (the lowest distance).
func (pq *priorityQueue[T]) Pop() interface{} {
	old := *pq
	n := len(old)
	it := old[n-1]
	*pq = old[0 : n-1]
	return it
}

// ShortestPath implements Dijkstra's algorithm to find the shortest path between two towns.
func ShortestPath[T comparable](g Graph[T], from, to T) (*Path[T], error) {
	pq := make(priorityQueue[T], 0)
	heap.Init(&pq)

	distances := make(map[T]Distance)

	// For from == to, we need a non-zero loop.
	// So we don't initialize distances[from] = 0 immediately if we want to find a cycle.

	neighbors := g.GetNeighbors(from)
	for _, edge := range neighbors {
		p := []T{from, edge.To}
		heap.Push(&pq, &item[T]{
			node:     edge.To,
			distance: edge.Dist,
			path:     p,
		})
	}

	for pq.Len() > 0 {
		current := heap.Pop(&pq).(*item[T])

		// If we reached the target node, return the path.
		if current.node == to {
			return &Path[T]{
				Nodes:    current.path,
				Distance: current.distance,
			}, nil
		}

		// If we have already found a shorter path to this node, skip it.
		if d, ok := distances[current.node]; ok && d <= current.distance {
			continue
		}
		distances[current.node] = current.distance

		// Explore neighbors
		for _, edge := range g.GetNeighbors(current.node) {
			newDist := current.distance + edge.Dist
			// If this path to neighbor is shorter, add it to the priority queue.
			if d, ok := distances[edge.To]; !ok || newDist < d {
				newPath := make([]T, 0, len(current.path)+1)
				newPath = append(newPath, current.path...)
				newPath = append(newPath, edge.To)
				heap.Push(&pq, &item[T]{
					node:     edge.To,
					distance: newDist,
					path:     newPath,
				})
			}
		}
	}

	// If we exhaust the priority queue without finding the target, return an error.
	return nil, ErrNoSuchRoute
}

// CountTripsByStops counts the number of different trips from 'from' to 'to' with a number of stops between minStops and maxStops.
func CountTripsByStops[T comparable](g Graph[T], from, to T, minStops, maxStops int) int {
	return countTripsDFS(g, from, to, 0, 0, minStops, maxStops, 0)
}

// countTripsDFS is a helper function that performs a depth-first search to count trips.
func countTripsDFS[T comparable](g Graph[T], current, target T, stops int, distance Distance, minStops, maxStops int, maxDist Distance) int {
	count := 0

	// Check if we reached the target with valid stops/distance
	if stops > 0 && current == target {
		reached := false
		if maxStops > 0 {
			if stops >= minStops && stops <= maxStops {
				reached = true
			}
		} else if maxDist > 0 {
			if distance < maxDist {
				reached = true
			}
		}
		if reached {
			count++
		}
	}

	// Prune search
	if maxStops > 0 && stops >= maxStops {
		return count
	}
	if maxDist > 0 && distance >= maxDist {
		return count
	}

	// Explore neighbors
	neighbors := g.GetNeighbors(current)
	for _, edge := range neighbors {
		count += countTripsDFS(g, edge.To, target, stops+1, distance+edge.Dist, minStops, maxStops, maxDist)
	}

	return count
}

// CountTripsByDistance counts the number of different trips from 'from' to 'to' with a total distance less than maxDist.
func CountTripsByDistance[T comparable](g Graph[T], from, to T, maxDist Distance) int {
	return countTripsDFS(g, from, to, 0, 0, 1, 0, maxDist)
}

// ComputeRouteDistance computes the total distance of a given path.
func ComputeRouteDistance[T comparable](g Graph[T], path []T) (Distance, error) {
	if len(path) < 2 {
		return 0, nil
	}

	var total Distance
	for i := 0; i < len(path)-1; i++ {
		dist, ok := g.GetEdge(path[i], path[i+1])
		if !ok {
			return 0, ErrNoSuchRoute
		}
		total += dist
	}

	return total, nil
}

// SearchConstraints defines filters for searching routes.
type SearchConstraints struct {
	MaxStops      *int
	MaxDistance   *int
	DistinctNodes bool
}

// DefaultMaxSearchDepth is the maximum depth to search for routes if no constraints are provided.
const DefaultMaxSearchDepth = 10

// SearchRoutes searches for all routes matching the given constraints.
func SearchRoutes[T comparable](g Graph[T], from, to T, constraints SearchConstraints) []Path[T] {
	var results []Path[T]
	var dfs func(current T, path []T, dist Distance, visited map[T]bool)

	dfs = func(current T, path []T, dist Distance, visited map[T]bool) {
		// Pruning
		if constraints.MaxStops != nil && len(path)-1 > *constraints.MaxStops {
			return
		}
		if constraints.MaxDistance != nil && int(dist) >= *constraints.MaxDistance {
			return
		}

		// Safety limit if no constraints provided to avoid infinite cycles
		if constraints.MaxStops == nil && constraints.MaxDistance == nil && len(path) > DefaultMaxSearchDepth {
			return
		}

		// If we reached the destination and the path length is greater than 1
		if len(path) > 1 && current == to {
			pathCopy := make([]T, len(path))
			copy(pathCopy, path)
			results = append(results, Path[T]{
				Nodes:    pathCopy,
				Distance: dist,
			})
		}

		// Explore neighbors
		neighbors := g.GetNeighbors(current)
		for _, edge := range neighbors {
			if constraints.DistinctNodes && visited[edge.To] {
				continue
			}

			newDist := dist + edge.Dist
			if constraints.MaxDistance != nil && int(newDist) >= *constraints.MaxDistance {
				continue
			}

			newPath := append(path, edge.To)
			if constraints.DistinctNodes {
				visited[edge.To] = true
				dfs(edge.To, newPath, newDist, visited)
				delete(visited, edge.To)
			} else {
				dfs(edge.To, newPath, newDist, visited)
			}
		}
	}

	initialVisited := map[T]bool{from: true}
	dfs(from, []T{from}, 0, initialVisited)

	return results
}
