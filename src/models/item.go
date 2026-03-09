// Package models defines domain entities for knapsack problems
package models

import "fmt"

// Item represents a product with weight and value properties
type Item struct {
	Name    string `json:"name"`
	Weight  float64 `json:"weight"` // in kg
	Value   float64 `json:"value"` // in dollars
	Ratio   float64 `json:"ratio"` // precomputed value/weight ratio
}

// NewItem creates a new item with computed ratio
func NewItem(name string, weight, value float64) *Item {
	return &Item{
		Name:   name,
		Weight: weight,
		Value:  value,
		Ratio:  value / weight,
	}
}

// String formats item for display
func (i *Item) String() string {
	return fmt.Sprintf("%s (%.2f kg, $%.2f)", i.Name, i.Weight)
}