# Rabin-Karp Polynomial Rolling Hash Substring Engine (`rabin_karp_roll_go_d68`)

> Category: **String Algorithms** | Language: **Go 1.22+**

## Overview

Finds every occurrence of a pattern in a text with the Rabin-Karp polynomial rolling hash, removing the outgoing character weighted by the highest power of the base and appending the incoming character in constant time per shift.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(N + M) rolling hash scan with verification on hash equality` |
| **Space Complexity** | `O(N) match positions plus O(1) hash state` |

## Mathematical & Safety Invariants

- Every reported position starts a slice that equals the pattern exactly.
- The empty pattern and patterns longer than the text produce no positions.
- The rolling hash after a shift equals the hash recomputed from scratch on the same window.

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
go test -v ./src/modules/rabin_karp_roll_go_d68
```

---
© 2026 Igor Kan
