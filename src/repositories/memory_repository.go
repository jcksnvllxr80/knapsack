// Package repositories provides implementations for the KnapsackSolverRepository interface
package repositories

import (
	"github.com/jcksnvllxr80/knapsack/src/models"
)

// KnapsackSolverRepository abstracts storage and retrieval of knapsack solver solutions.
// This allows different backends such as in-memory, file-based, or database implementations.
type KnapsackSolverRepository interface {
	// SaveSolution stores a solution to be persisted
	SaveSolution(problemID string, solution *models.Solution) error

	// GetSolution retrieves a previously saved solution
	GetSolution(problemID string) (*models.Solution, error)

	// GetAllSolutions returns all saved solutions
	GetAllSolutions() ([]*models.Solution, error)
}

// MemoryRepository implements in-memory storage for knapsack solver solutions
type MemoryRepository struct {
	solutions map[string]*models.Solution
}

// NewMemoryRepository creates a new in-memory repository
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		solutions: make(map[string]*models.Solution),
	}
}

// SaveSolution stores a solution to be persisted. For in-memory storage, this is an O(1) operation.
func (r *MemoryRepository) SaveSolution(problemID string, solution *models.Solution) error {
	if r.solutions == nil {
		r.solutions = make(map[string]*models.Solution)
	}

	r.solutions[problemID] = solution
	return nil
}

// GetSolution retrieves a previously saved solution from storage.
func (r *MemoryRepository) GetSolution(problemID string) (*models.Solution, error) {
	solution, exists := r.solutions[problemID]
	if !exists {
		return nil, nil // Using nil to indicate "not found" instead of returning an error
	}

	return solution, nil
}

// GetAllSolutions returns all saved solutions from storage.
func (r *MemoryRepository) GetAllSolutions() ([]*models.Solution, error) {
	solutions := make([]*models.Solution, 0, len(r.solutions))

	for _, solution := range r.solutions {
		solutions = append(solutions, solution)
	}

	return solutions, nil
}