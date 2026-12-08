# Reed-Solomon Erasure Codec over GF(256) (`reed_solomon_erasures_go_d66`)

> Category: **Coding Theory** | Language: **Go 1.22+**

## Overview

Encodes a systematic Reed-Solomon code by interpolating the message symbols at the first k evaluation points of GF(256) and evaluating the unique polynomial at all n points, then reconstructs every symbol from any k surviving positions by Lagrange interpolation and rejects survivors inconsistent with the interpolated polynomial.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n * k^2) Lagrange interpolation over GF(256) for encoding and erasure decoding` |
| **Space Complexity** | `O(n + k) symbol buffers and O(k) interpolation accumulators` |

## Mathematical & Safety Invariants

- The first k encoded symbols equal the original message symbols.
- Decoding succeeds whenever at least k of n symbols survive erasure.
- A received word that disagrees with the interpolated polynomial at a surviving position is rejected.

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
go test -v ./src/modules/reed_solomon_erasures_go_d66
```

---
© 2026 Igor Kan
