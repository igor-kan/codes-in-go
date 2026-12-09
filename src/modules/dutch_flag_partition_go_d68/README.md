# Dijkstra Three-Way Dutch National Flag Partitioner (`dutch_flag_partition_go_d68`)

> Category: **Array Partitioning** | Language: **Go 1.22+**

## Overview

Partitions a slice in place into values below, equal to, and above a pivot with the one-pass three-pointer Dutch national flag loop, returning the half-open bounds of the equal region.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n) single-pass three-pointer partition` |
| **Space Complexity** | `O(1) auxiliary storage` |

## Mathematical & Safety Invariants

- Every element before the low bound is strictly below the pivot.
- Every element in the equal band equals the pivot and all later elements exceed it.
- The multiset of values is preserved by the partition.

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
go test -v ./src/modules/dutch_flag_partition_go_d68
```

---
© 2026 Igor Kan
