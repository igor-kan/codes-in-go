# Lempel-Ziv 76 Parse Complexity Factorizer (`lempel_ziv76_factor_go_d64`)

> Category: **String Algorithms** | Language: **Go 1.22+**

## Overview

Factors an arbitrary byte string with the LZ76 parsing rule: at each cursor take the longest prefix that already occurs strictly earlier and extend it by one fresh byte, exposing the parse as ordered source ranges and the LZ76 complexity count.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n^2) prefix-scan factorization with naive substring membership checks` |
| **Space Complexity** | `O(n) factor records plus input storage` |

## Mathematical & Safety Invariants

- Concatenating every factor text reproduces the original input exactly.
- Every factor except a terminal whole-suffix factor adds one byte beyond its earlier match.
- The reported complexity equals the number of emitted factors.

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
go test -v ./src/modules/lempel_ziv76_factor_go_d64
```

---
© 2026 Igor Kan
