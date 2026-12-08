# ISAP Gap-Relabel Maximum Flow Solver (`isap_max_flow_go_d66`)

> Category: **Network Flow** | Language: **Go 1.22+**

## Overview

Computes maximum s-t flow with the improved shortest augmenting path method, maintaining exact distance-to-sink labels, a gap heuristic that stops relabelling once an empty label class appears, and current-arc pointers that avoid rescanning saturated edges.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(V^2 * E) improved shortest augmenting path with distance labels, gap heuristic, and current-arc pointers` |
| **Space Complexity** | `O(V + E) residual adjacency, distance labels, gap counters, and parent arcs` |

## Mathematical & Safety Invariants

- The returned flow equals the capacity of a minimum s-t cut.
- Every augmentation uses only residual edges with positive capacity.
- Flow is zero whenever the sink is unreachable from the source in the residual graph.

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
go test -v ./src/modules/isap_max_flow_go_d66
```

---
© 2026 Igor Kan
