# Burrows-Wheeler Rotation Transform and LF Inverse (`burrows_wheeler_codec_go_d64`)

> Category: **Data Compression** | Language: **Go 1.22+**

## Overview

Transforms a byte string into its Burrows-Wheeler last column together with the primary rotation index by sorting all cyclic rotations, and inverts the transform with a stable first-to-last LF mapping.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n^2 log n) rotation comparison sort plus O(n) LF-mapping inverse` |
| **Space Complexity** | `O(n) rotation index and last-column buffers` |

## Mathematical & Safety Invariants

- Inverting the transform reproduces the original byte string exactly.
- The transformed last column is a permutation of the input bytes.
- The primary index identifies the row containing the original rotation.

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
go test -v ./src/modules/burrows_wheeler_codec_go_d64
```

---
© 2026 Igor Kan
