# Integer Ternary Search Unimodal Peak Locator (`ternary_search_d69`)

> Category: **Search Algorithms** | Language: **Go 1.22+**

## Overview

Locates the maximum of a strictly unimodal integer sequence by splitting the live interval into thirds, discarding the third that cannot contain the peak, and scanning the final two-element window exactly.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(log n) two-probe interval narrowing plus O(1) cleanup` |
| **Space Complexity** | `O(1) auxiliary indices` |

## Mathematical & Safety Invariants

- The returned index always addresses an element of the input.
- For a strictly bitonic input the returned index is the unique peak.
- The returned value is never smaller than any element of the input.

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
go test -v ./src/modules/ternary_search_d69
```

---
© 2026 Igor Kan
