package domain_test

import (
	"hh-rail/domain"
	"hh-rail/lib/logger"
	"hh-rail/usecase"
	"math/rand"
	"testing"
)

func FuzzGraphParser(f *testing.F) {
	parser := domain.TownParser{}
	l := logger.New(false)
	gs := usecase.NewGraphService[domain.Town](parser, l)
	f.Add("AB5, BC4, CD8")
	f.Add("A B 5, B C 4")
	f.Add("")
	f.Add("!!!")

	f.Fuzz(func(t *testing.T, input string) {
		_ = gs.UpdateGraph(input)
	})
}

func BenchmarkShortestPath(b *testing.B) {
	g := domain.NewAdjacencyListGraph[domain.Town]()
	// Create a synthetic graph
	nodes := 100
	for i := 0; i < nodes; i++ {
		for j := 0; j < 5; j++ {
			from, _ := domain.NewTown(string(rune('A'+i%26)) + "X")
			to, _ := domain.NewTown(string(rune('A'+(i+j+1)%26)) + "Y")
			g.AddEdge(from, to, domain.Distance(rand.Intn(10)+1))
		}
	}

	towns := g.GetNodes()
	if len(towns) < 2 {
		return
	}
	from, to := towns[0], towns[len(towns)-1]

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = domain.ShortestPath(g, from, to)
	}
}

func BenchmarkCountTripsByDistance(b *testing.B) {
	g := domain.NewAdjacencyListGraph[domain.Town]()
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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = domain.CountTripsByDistance(g, "C", "C", 100)
	}
}

func BenchmarkSearchRoutes(b *testing.B) {
	g := domain.NewAdjacencyListGraph[domain.Town]()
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

	maxDist := 100
	constraints := domain.SearchConstraints{
		MaxDistance: &maxDist,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = domain.SearchRoutes(g, "C", "C", constraints)
	}
}
