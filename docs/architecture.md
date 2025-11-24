# Architecture Overview

## Project Goal
This project takes tetromino inputs from a file, and attempts to fit them into the smallest possible square using backtracking or Algorithm X.

## High-Level Structure
- cmd/tetris-optimizer: program entrypoint
- internal/parser: handles input and validation
- internal/tetromino: tetromino data structure and rotation handling
- internal/board: game board representation
- internal/solver:
  - backtracking implementation
  - Algorithm X implementation
- testdata: sample input files
- docs: documentation and analysis

## Data Flow
input file → parser → tetromino objects → solver → board → stdout

