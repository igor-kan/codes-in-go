# Sutherland-Hodgman Convex Rectangle Polygon Clipper (`sutherland_hodgman_go_d67`)

> Category: **Computational Geometry** | Language: **Go 1.22+**

## Overview

Clips an arbitrary polygon against an axis-aligned rectangle through four successive Sutherland-Hodgman half-plane passes, preserving vertex order, inserting boundary intersections on every crossing, and dropping the polygon whenever a pass leaves no vertices.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(V) four half-plane passes over the polygon vertices` |
| **Space Complexity** | `O(V) intermediate ordered vertex buffers` |

## Mathematical & Safety Invariants

- Every returned vertex lies inside the closed axis-aligned clipping rectangle.
- Clipping a polygon that already fits inside the rectangle preserves its vertices and order.
- The clipped polygon area is never larger than the original polygon area.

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
go test -v ./src/modules/sutherland_hodgman_go_d67
```

---
© 2026 Igor Kan
