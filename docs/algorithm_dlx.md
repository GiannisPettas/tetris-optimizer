# Algorithm X / Dancing Links

## Exact Cover Problem
The tetris fitting problem is represented as an exact cover matrix.

## Concept
Each possible tetromino placement corresponds to a row.
Each board cell corresponds to a column.

## Goal
Select a set of rows so each column is covered exactly once.

## Dancing Links
Efficient traversal using DLL circular pointers.

## Benefit
Very fast for dense problem sets with many possible placements.

## Our usage
Only applied when input size exceeds threshold.
