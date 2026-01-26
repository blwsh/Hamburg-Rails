package domain

// Distance represents the distance between two nodes in the graph.
type Distance int

// Edge represents a directed edge in the graph with a distance.
type Edge[T comparable] struct {
	From T
	To   T
	Dist Distance
}

// Path represents a sequence of nodes in the graph along with the total distance.
type Path[T comparable] struct {
	Nodes    []T
	Distance Distance
}
