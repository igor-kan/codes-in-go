# Iterative Cooper-Harvey-Kennedy Dominator Tree Builder (`dominator_tree_go_d65`)

> Category: **Graph Algorithms** | Language: **Go 1.22+**

## Overview

Builds the immediate-dominator tree of a control-flow graph from a designated entry node using reverse postorder numbering and repeated path-intersection fixpoint updates, leaving unreachable nodes with a sentinel parent.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(V^2 + E) iterative reverse-postorder dominance fixpoint with path intersection` |
| **Space Complexity** | `O(V + E) reverse-postorder, predecessor, and immediate-dominator arrays` |

## Mathematical & Safety Invariants

- Every reachable node other than the entry has an immediate dominator that itself is reachable.
- Removing a node's immediate dominator makes that node unreachable from the entry.
- Following immediate-dominator links from any reachable node reaches the entry in finitely many steps.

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
go test -v ./src/modules/dominator_tree_go_d65
```

---
© 2026 Igor Kan
