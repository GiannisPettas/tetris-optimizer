# Performance Strategy

## Small inputs
Use classic backtracking – minimal overhead.

## Large inputs
Use DLX – fast exact cover solver.

## Dynamic selection
if fileSize > THRESHOLD_BYTES → use Algorithm X
else → use backtracking

## Threshold tuning
Empirical observation required.
