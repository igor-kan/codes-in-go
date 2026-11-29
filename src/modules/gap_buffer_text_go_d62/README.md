# Cursor Gap Buffer with Amortized Constant-Time Editing (`gap_buffer_text_go_d62`)

> Category: **Text Buffers** | Language: **Go 1.22+**

## Overview

Maintains editable byte text as two contiguous runs separated by a movable gap, so typing and backspacing near the cursor touch one cell while arbitrary cursor jumps rotate bytes through the gap.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(1) amortized insertion and backspace, O(k) cursor movement by k bytes` |
| **Space Complexity** | `O(text length) plus gap capacity` |

## Mathematical & Safety Invariants

- The cursor equals the start offset of the gap at every observable point.
- Cursor movement never changes the logical text, only the gap location.
- Deleting more characters than precede the cursor removes exactly the preceding text.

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
go test -v ./src/modules/gap_buffer_text_go_d62
```

---
© 2026 Igor Kan
