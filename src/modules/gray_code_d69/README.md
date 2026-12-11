# Reflected Binary Gray Codec and Sequencer (`gray_code_d69`)

> Category: **Bit Manipulation** | Language: **Go 1.22+**

## Overview

Implements the reflected binary Gray code through the single-shift exclusive-or encoding, the folded exclusive-or decoding, and a sequence builder that enumerates successive codewords with a one-bit transition between neighbours.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(1) encode and O(log value) decode with O(2^bits) sequence build` |
| **Space Complexity** | `O(2^bits) sequence buffer` |

## Mathematical & Safety Invariants

- Encoding and then decoding any 64-bit value recovers it exactly.
- Consecutive codewords in a built sequence differ in exactly one bit.
- A sequence of k bits contains exactly two to the k distinct codewords.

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
go test -v ./src/modules/gray_code_d69
```

---
© 2026 Igor Kan
