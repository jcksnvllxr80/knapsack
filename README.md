# Knapsack Solver

A lightweight **Go** implementation of knapsack problem solvers, using greedy algorithms for both 0/1 and fractional variants. This library demonstrates the Builder pattern in Go's type system.

## Features

- ✅ Multiple solver implementations (GreedySolver)
- ✅ Domain-driven architecture with clear separation of concerns
- ✅ Easy to integrate into larger projects
- ✅ Clean, well-documented code

## Running Locally

```bash
# Navigate to the project directory
cd knapsack

# Build and run
go run ./src/app/main.go
```

Or build the binary:

```bash
go build -o knapsack ./src/app/main.go
./knapsack
```

## Project Structure

```
knapsack/
├── go.mod                      # Go module definition
├── README.md                   # This file
├── .gitignore                  # Git ignore rules
└── src/
    ├── app/                    # Application entry point
    │   └── main.go
    ├── models/                 # Domain entities
    │   ├── item.go            # Item type definition
    │   ├── problem.go         # KnapsackProblem type
    │   └── solution.go        # Solution type
    ├── solvers/               # Algorithm implementations
    │   └── knapsack_solvers.go # GreedySolver implementation
    ├── builders/              # Problem construction
    │   └── knapsack_builder.go
    └── repositories/          # Storage implementations
        └── memory_repository.go
```

## Domain Entities

- **Item**: Represents a product with name, weight, value, and calculated ratio
- **KnapsackProblem**: Defines the problem with capacity and available items  
- **Solution**: Contains selected items, total value, and remaining capacity
- **Solver**: Abstract interface for knapsack algorithm implementations

## License

MIT License - see LICENSE file for details.