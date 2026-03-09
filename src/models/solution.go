// Package models defines domain entities for knapsack problems
package models

import "fmt"

// Solution represents the solution to a knapsack problem
type Solution struct {
	Items           []*Item      // complete items (0/1 knapsack)
	FractionalItems map[string]float64 // fractional items (fractional knapsack)
	TotalValue      float64    // total value of selected items
	CapacityUsed    int        // capacity used by selected items
	RemainingSpace  int        // remaining space in knapsack
}

// NewSolution creates a new solution instance
func NewSolution() *Solution {
	return &Solution{
		FractionalItems: make(map[string]float64),
		Items:           make([]*Item, 0),
	}
}

// String formats solution for display
func (s *Solution) String() string {
	result := fmt.Sprintf("Total Value: $%.2f\n", s.TotalValue)
	result += fmt.Sprintf("Capacity Used: %d / %d\n", s.CapacityUsed, 50)
	result += "\nItems Selected:\n"

	for _, item := range s.Items {
		result += fmt.Sprintf("  - %s\n", item.String())
	}

	if len(s.FractionalItems) > 0 {
		result += "\nFractional Items (partial selection):\n"
		for name, fraction := range s.FractionalItems {
			result += fmt.Sprintf("  - %.2f of %s\n", fraction, name)
		}
	}

	return result
}