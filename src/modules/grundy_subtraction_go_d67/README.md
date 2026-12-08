# Sprague-Grundy Subtraction Game Solver (`grundy_subtraction_go_d67`)

> Category: **Game Theory** | Language: **Go 1.22+**

## Overview

Computes Grundy numbers for the impartial subtraction game in which a player removes any allowed positive amount not exceeding the pile, taking the mex of every reachable successor value, and reports both the full table and the winning flag for each position.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n * m) mex dynamic program over pile sizes and legal moves` |
| **Space Complexity** | `O(n) Grundy values and win flags` |

## Mathematical & Safety Invariants

- The Grundy value of a position is the mex of the Grundy values of all positions reachable by one legal move.
- A non-zero Grundy value marks a winning position for the player to move.
- Removing from an empty pile is never legal and leaves the Grundy value zero.

## Module Architecture

| File | Lifecycle Role |
| :--- | :--- |
| `types.go` | Stage 01 |
| `errors.go` | Stage 02 |
| `interface.go` | Stage 03 |
| `core.go` | Stage 04 |
| `validation.go` | Stage 05 |
| `fast_path.go` | Stage 06 |
| `concurrent.go` | Stage 07 |
| `invariants.go` | Stage 08 |
| `unit_test.go` | Stage 09 |
| `property_test.go` | Stage 10 |
| `benchmark_test.go` | Stage 11 |
| `README.md` | Stage 12 |

## Verification & Execution Example

```text
go test -v ./src/modules/grundy_subtraction_go_d67
```

---
© 2026 Igor Kan
