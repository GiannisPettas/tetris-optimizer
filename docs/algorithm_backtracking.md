# Backtracking Solver

## Basic Idea
Try to place each tetromino on the board in every position and orientation recursively.

## Steps
1. start with smallest possible board size
2. try to place tetromino
3. if successful → continue to next
4. if fails → backtrack and move shape
5. if all shapes placed → success

## Complexity
Worst-case exponential.

## Pruning optimizations (planned)
- bounding box fitting
- dead space region detection
- elimination of symmetric equivalents
