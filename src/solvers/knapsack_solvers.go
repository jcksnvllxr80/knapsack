// Package solvers provides the interface for solving knapsack problems
package solvers

import (
	"github.com/jcksnvllxr80/knapsack/src/models"
)

// Solver abstracts the knapsack problem solution process
type Solver interface {
	Solve(problem *models.KnapsackProblem) (*models.Solution, error)
}

// GreedySolver implements a greedy solver for fractional and 0/1 knapsack problems
type GreedySolver struct{}

// NewGreedySolver creates a new GreedySolver instance
func NewGreedySolver() *GreedySolver {
	return &GreedySolver{}
}

// Solve implements the greedy strategy: sort items by value/weight ratio and pick
// items until capacity is reached, possibly taking a fractional item last
func (s *GreedySolver) Solve(problem *models.KnapsackProblem) (*models.Solution, error) {
	// Check if problem has valid data
	if len(problem.Items) == 0 || problem.Capacity <= 0 {
		return nil, nil
	}

	// Sort items by value/weight ratio (descending) for greedy approach
	sortedItems := make([]*models.Item, 0, len(problem.Items))
	for _, item := range problem.Items {
		if item.Ratio > 0 {
			sortedItems = append(sortedItems, item)
		}
	}

	// Sort by ratio descending (items with higher value/weight go first)
	sortByRatio(sortedItems)

	// Build solution
	solution := models.NewSolution()

	remainingCapacity := float64(problem.Capacity)
	for _, item := range sortedItems {
		if remainingCapacity <= 0 {
			break
		}

		// Calculate how much of this item we can take
		// For full item, we take it if weight fits
		if item.Weight <= remainingCapacity {
			// Take full item (0/1 knapsack behavior)
			solution.Items = append(solution.Items, item)
			remainingCapacity -= float64(item.Weight)
		} else {
			// Take fraction only (fractional knapsack) - take as much as fits
			fractionToTake := remainingCapacity / float64(item.Weight)
			solution.FractionalItems[item.Name] = fractionToTake
			solution.TotalValue += fractionToTake * item.Value
			break // Done after fractional item
		}
	}

	// Calculate used capacity and remaining space - cast to int for solution fields
	solution.CapacityUsed = int(float64(problem.Capacity) - remainingCapacity)
	solution.RemainingSpace = int(remainingCapacity)

	return solution, nil
}

// Helper function to sort items by ratio (descending)
func sortByRatio(items []*models.Item) {
	// Simple bubble sort for demonstration - would use proper sorting in production
	for i := 0; i < len(items)-1; i++ {
		for j := 0; j < len(items)-i-1; j++ {
			if items[j].Ratio < items[j+1].Ratio {
				items[j], items[j+1] = items[j+1], items[j]
			}
		}
	}
}