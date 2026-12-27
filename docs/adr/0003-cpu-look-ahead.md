# ADR-0003: Let the strong CPU look ahead within a work budget

## Status

Accepted

## Date

2026-12-27

## Context

The strong CPU rated each move by its immediate effects. On 8×8 it beat random play in 95% of the games, but only 35% against an opponent that looks one move ahead and 12% against one that looks three moves ahead. The server runs on a small shared CPU, and boards have up to 20×20 squares.

## Decision

`internal/domain/ReversiSearch.go` searches with alpha-beta pruning, one move deeper each time, for the strong level only.

- A budget limits the squares it looks at. When it runs out, the CPU plays the best move of the last depth it finished. The CPU can move several times in one reply while the player has to pass, so each further move gets half the budget.
- Squares are rated by their distance to the edges, and by whether the corner beside them is empty. This works for every board size.
- It chooses at random among equally good moves, so that games differ.
- It works on its own copy of the board and adds no state to the stored game. Its moves come from the list the game rules allow.

## Alternatives

- **A time limit:** the same position would lead to other moves on a slower machine, and tests would not be repeatable.
- **A fourth level:** the old strong level was hardly stronger than the normal one, so keeping it had no value.
- **A trained model (TensorFlow):** needs training data and a large dependency for a game that a simple search already plays well.

## Consequences

- `searchBudget` sets both the strength and the reply time. With 300,000, the CPU won 198 of 199 games against an opponent that looks three moves ahead. In a container with 0.1 CPU, like Render's free plan, its replies took at most 0.2 seconds. On Render, 172 moves each of the easy and the strong level took equally long (median 0.32 seconds). Replies of about 2 seconds also occur there without any CPU move, so compare the levels in the same run before changing the budget.
- The step from the normal to the strong level is large.
- The analysis that only the old strong level used is removed.
