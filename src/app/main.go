// Package main provides the entry point for the knapsack solver application
package main

import (
	"fmt"
	"os"

	"github.com/jcksnvllxr80/knapsack/src/builders"
	"github.com/jcksnvllxr80/knapsack/src/models"
	"github.com/jcksnvllxr80/knapsack/src/repositories"
	"github.com/jcksnvllxr80/knapsack/src/solvers"
)

func main() {
	// Define available items with name, weight (kg), and value ($)
	items := []*models.Item{
		models.NewItem("laptop", 2.16, 900),      // Ratio: 416.67 $/kg
		models.NewItem("camera", 1.06, 450),      // Ratio: 424.53 $/kg  
		models.NewItem("headphones", 0.23, 80),   // Ratio: 347.83 $/kg
		models.NewItem("watch", 0.18, 90),        // Ratio: 500 $/kg
		models.NewItem("sunglasses", 0.12, 60),   // Ratio: 500 $/kg
		models.NewItem("umbrella", 0.43, 70),     // Ratio: 162.79 $/kg
		models.NewItem("water bottle", 0.68, 20), // Ratio: 29.41 $/kg
		models.NewItem("book", 0.54, 30),         // Ratio: 55.56 $/kg
	}

	// Create knapsack builder and build the problem instance with capacity of 50 kg
	knapsackBuilder := builders.NewKnapsackBuilder(items, 50)
	problem := knapsackBuilder.Build()

	// Print available items to console (for demonstration purposes)
	fmt.Println(problem.String())
	fmt.Println()

	// Solve the problem using a greedy solver strategy that considers item ratios
	solver := solvers.NewGreedySolver()
	repository := repositories.NewMemoryRepository()

	// Solve and store solution with unique problem ID
	solution, err := solver.Solve(problem)
	if err != nil {
		fmt.Printf("Error solving knapsack problem: %v\n", err)
		os.Exit(1)
	}

	// Save solution for retrieval later (demonstrating repository usage)
	err = repository.SaveSolution("knapsack-50kg-problem", solution)
	if err != nil {
		fmt.Printf("Error saving solution: %v\n", err)
		os.Exit(1)
	}

	// Print solution results
	fmt.Println(solution.String())
	fmt.Println("✓ Solution saved successfully!")
	
	_ = problem // Avoid unused variable warning from linter
}