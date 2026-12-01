# Huffman Priority Queue Prefix Codec (`huffman_prefix_codec_go_d64`)

> Category: **Data Compression** | Language: **Go 1.22+**

## Overview

Builds an optimal Huffman prefix code from symbol frequencies by repeatedly merging the two lightest subtrees in a deterministic min-heap, assigns root-to-leaf bit strings, and decodes by walking the same tree bit by bit.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(k log k) heap merging plus O(L) DFS code assignment where k is alphabet size` |
| **Space Complexity** | `O(k) tree nodes and O(2k) heap entries` |

## Mathematical & Safety Invariants

- Every emitted code is a non-empty binary string.
- No codeword is a prefix of any other codeword.
- Encoding then decoding any supported byte string reproduces it exactly.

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
go test -v ./src/modules/huffman_prefix_codec_go_d64
```

---
© 2026 Igor Kan
