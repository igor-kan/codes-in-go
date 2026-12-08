# Stein Binary Greatest Common Divisor Engine (`binary_gcd_go_d67`)

> Category: **Number Theory** | Language: **Go 1.22+**

## Overview

Computes the greatest common divisor of two 64-bit integers with the binary Euclidean algorithm, stripping common factors of two through trailing-zero counts and replacing division by halving and subtraction until one operand vanishes.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(log min(|a|, |b|)) common-factor shifts and subtract-halve rounds` |
| **Space Complexity** | `O(1) auxiliary scalars` |

## Mathematical & Safety Invariants

- The result divides both inputs exactly.
- The result equals the classical Euclidean greatest common divisor.
- The identities gcd(a, 0) = |a| and gcd(0, 0) = 0 hold for all inputs.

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
go test -v ./src/modules/binary_gcd_go_d67
```

---
© 2026 Igor Kan
