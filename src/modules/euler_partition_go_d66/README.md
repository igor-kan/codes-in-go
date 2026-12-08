# Euler Pentagonal Partition Counter (`euler_partition_go_d66`)

> Category: **Combinatorics** | Language: **Go 1.22+**

## Overview

Counts integer partitions with Euler's generalized pentagonal number recurrence and counts partitions into distinct parts with a descending 0/1 dynamic program that agrees with the classical odd-parts identity.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n^2) pentagonal recurrence for p(n) and O(n^2) subset dynamic program for distinct partitions` |
| **Space Complexity** | `O(n) rolling table of partition counts` |

## Mathematical & Safety Invariants

- The partition count of n equals the number of nonincreasing sequences of positive integers summing to n.
- The distinct-partition count of n equals the partition count of n into odd parts.
- The recurrence reproduces the base value p(0) = 1 and the initial sequence one through ten.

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
go test -v ./src/modules/euler_partition_go_d66
```

---
© 2026 Igor Kan
