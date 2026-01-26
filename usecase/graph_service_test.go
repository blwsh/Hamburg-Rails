package usecase_test

import (
	"testing"

	"hh-rail/domain"
	"hh-rail/lib/logger"
	"hh-rail/usecase"
)

func TestGraphService_UpdateGraph_Validation(t *testing.T) {
	l := logger.New(false)
	gs := usecase.NewGraphService[domain.Town](domain.TownParser{}, l)

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid single edge", "AB5", false},
		{"valid multiple edges", "AB5, BC4, CD8", false},
		{"invalid town name (too long)", "AVeryLongTownNameB5", true},
		{"invalid town name (numeric)", "A15", true},
		{"invalid distance (non-numeric)", "ABC", true},
		{"invalid distance (negative)", "AB-5", true},
		{"duplicate edge", "AB5, AB4", true},
		{"malformed token", "A", true},
		{"empty input", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := gs.UpdateGraph(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateGraph() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGraphService_SearchRoutes(t *testing.T) {
	l := logger.New(false)
	gs := usecase.NewGraphService[domain.Town](domain.TownParser{}, l)
	// Seed graph: AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7
	err := gs.UpdateGraph("AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7")
	if err != nil {
		t.Fatalf("failed to seed graph: %v", err)
	}

	t.Run("A to C limit 2", func(t *testing.T) {
		results := gs.SearchRoutes("A", "C", domain.SearchConstraints{}, 2)
		if len(results) != 2 {
			t.Errorf("expected 2 results, got %d", len(results))
		}
		// Shortest should be ABC (9)
		if results[0].Distance != 9 {
			t.Errorf("expected distance 9, got %d", results[0].Distance)
		}
	})

	t.Run("C to C maxStops 3", func(t *testing.T) {
		maxStops := 3
		results := gs.SearchRoutes("C", "C", domain.SearchConstraints{MaxStops: &maxStops}, 10)
		// CDC (16, 2 stops), CEBC (9, 3 stops)
		if len(results) != 2 {
			t.Errorf("expected 2 results, got %d", len(results))
		}
	})

	t.Run("distinct nodes", func(t *testing.T) {
		// A to C via distinct nodes
		results := gs.SearchRoutes("A", "C", domain.SearchConstraints{DistinctNodes: true}, 10)
		for _, r := range results {
			seen := make(map[string]bool)
			for _, town := range r.Path {
				if seen[town] {
					t.Errorf("path %v contains duplicate node %s", r.Path, town)
				}
				seen[town] = true
			}
		}
	})
}
