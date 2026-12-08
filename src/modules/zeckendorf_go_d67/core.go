package mod_zeckendorf_go_d67

func FibonacciTable(limit int64) []int64 {
	fib := []int64{1, 2}
	for {
		last := fib[len(fib)-1]
		prev := fib[len(fib)-2]
		if last > limit || prev > limit-last {
			break
		}
		fib = append(fib, last+prev)
	}
	return fib
}

func ZeckendorfRepresent(n int64) ZeckendorfForm {
	if n < 0 || n == 0 {
		return ZeckendorfForm{Indices: []int{}, Total: 0}
	}
	fib := FibonacciTable(n)
	indices := make([]int, 0, len(fib))
	var total int64
	remaining := n
	for i := len(fib) - 1; i >= 0; {
		if fib[i] <= remaining {
			indices = append(indices, i)
			total += fib[i]
			remaining -= fib[i]
			i -= 2
		} else {
			i--
		}
	}
	for left, right := 0, len(indices)-1; left < right; left, right = left+1, right-1 {
		indices[left], indices[right] = indices[right], indices[left]
	}
	return ZeckendorfForm{Indices: indices, Total: total}
}
