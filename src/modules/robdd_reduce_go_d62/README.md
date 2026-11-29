# Reduced Ordered Binary Decision Diagram with Apply Cache (`robdd_reduce_go_d62`)

> Category: **Boolean Decision Diagrams** | Language: **Go 1.22+**

## Overview

Builds reduced ordered binary decision diagrams for Boolean functions over a fixed variable order, combining diagrams with memoized apply operations, structural reduction, and exact model counting.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(|A| * |B|) apply over node sets, O(nodes) satisfying-count recursion` |
| **Space Complexity** | `O(nodes) unique and memo tables` |

## Mathematical & Safety Invariants

- Shannon expansion nodes are unique for each variable, low, and high triple.
- Nodes with identical low and high children are eliminated during construction.
- The satisfying count matches brute-force enumeration of all assignments.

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
go test -v ./src/modules/robdd_reduce_go_d62
```

---
© 2026 Igor Kan
