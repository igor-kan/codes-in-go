# Brent Cycle-Finding Pollard Rho Prime Factorizer (`pollard_rho_brent_factor_go_d63`)

> Category: **Number Theory** | Language: **Go 1.22+**

## Overview

Splits 64-bit composites with Brent's batched cycle-finding variant of Pollard rho and certifies every leaf with a deterministic Miller-Rabin test for the full unsigned 64-bit range.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n^(1/4)) expected modular multiplications per composite split plus logarithmic primality tests` |
| **Space Complexity** | `O(log n) recursion depth and factor accumulator` |

## Mathematical & Safety Invariants

- The product of emitted prime powers equals the input exactly.
- Every emitted factor passes deterministic Miller-Rabin primality testing.
- Factors are returned in ascending prime order with multiplicities.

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
go test -v ./src/modules/pollard_rho_brent_factor_go_d63
```

---
© 2026 Igor Kan
