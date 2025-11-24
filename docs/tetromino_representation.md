# Tetromino Representation

## Concept
Tetrominoes are represented as a set of 4 normalized points:
[(x1,y1), (x2,y2), (x3,y3), (x4,y4)]

## Normalization
The minimal x,y of the shape is aligned to (0,0)

## Advantages
- easy placement with offset
- easy rotation
- compact
- format-independent from input padding

## Rotations
All unique rotations of each tetromino are generated.
Duplicates are eliminated.