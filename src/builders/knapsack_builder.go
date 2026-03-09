// Package builders provides builders for constructing knapsack problems
package builders

import (
	"github.com/jcksnvllxr80/knapsack/src/models"
)

// Builder abstracts problem construction
type Builder interface {
	Build() *models.KnapsackProblem
}

// KnapsackBuilder implements the builder for knapsack problems
type KnapsackBuilder struct {
	items   []*models.Item
	capacity int
}

// NewKnapsackBuilder creates a new builder instance
func NewKnapsackBuilder(items []*models.Item, capacity int) *KnapsackBuilder {
	return &KnapsackBuilder{
		items:     items,
		capacity:  capacity,
	}
}

// Build creates the knapsack problem from the builder's data
func (b *KnapsackBuilder) Build() *models.KnapsackProblem {
	return models.NewKnapsackProblem(b.items, b.capacity)
}