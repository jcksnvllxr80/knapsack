// Package models defines domain entities for knapsack problems
package models

import (
	"fmt"
)

// KnapsackProblem represents a knapsack problem with items and capacity
type KnapsackProblem struct {
	Capacity int        // maximum weight capacity in kg
	Items    []*Item    // available items to choose from
}

// NewKnapsackProblem creates a new knapsack problem
func NewKnapsackProblem(items []*Item, capacity int) *KnapsackProblem {
	return &KnapsackProblem{
		Capacity: capacity,
		Items:    items,
	}
}

// String formats problem for display
func (p *KnapsackProblem) String() string {
	result := fmt.Sprintf("Knapsack Problem:\n")
	result += fmt.Sprintf("  Capacity: %d kg\n", p.Capacity)
	result += "\nAvailable Items:\n"
	
	for _, item := range p.Items {
		ratioStr := fmt.Sprintf("%.2f", item.Ratio)
		result += fmt.Sprintf("    - %s (weight: %.2f, value: $%.2f, ratio: %s)\n", 
			item.Name, item.Weight, item.Value, ratioStr)
	}
	
	return result
}