# Path-Copying Persistent Range-Sum Segment Tree (`persistent_segtree_go_d65`)

> Category: **Persistent Data Structures** | Language: **Go 1.22+**

## Overview

Stores an immutable sequence as a path-copying segment tree where every point replacement returns a fresh root while untouched subtrees are shared, giving historical range sums across an unbounded version chain.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(log N) point replacement and range query per version` |
| **Space Complexity** | `O(N + U log N) shared nodes for N leaves and U updates` |

## Mathematical & Safety Invariants

- Querying an older version never reflects later updates.
- Every version root spans the same index range and reports the sum of its own logical snapshot.
- A version created by replacing one index differs from its parent at exactly the path to that leaf.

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
go test -v ./src/modules/persistent_segtree_go_d65
```

---
© 2026 Igor Kan
