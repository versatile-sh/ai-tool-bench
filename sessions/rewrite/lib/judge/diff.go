package main

type hunk struct{ a1, a2, b1, b2 int }

const mostSteps = 20_000

func diff(a, b []token) []hunk {
	from, to := 0, 0
	for from < len(a) && from < len(b) && a[from].text == b[from].text {
		from++
	}
	for to < len(a)-from && to < len(b)-from && a[len(a)-1-to].text == b[len(b)-1-to].text {
		to++
	}
	return shifted(shortest(a[from:len(a)-to], b[from:len(b)-to]), from)
}

func shifted(list []hunk, by int) []hunk {
	for i := range list {
		list[i] = hunk{list[i].a1 + by, list[i].a2 + by, list[i].b1 + by, list[i].b2 + by}
	}
	return list
}

func shortest(a, b []token) []hunk {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	if n == 0 || m == 0 {
		return []hunk{{0, n, 0, m}}
	}
	reach := make([]int32, 2*min(n+m, mostSteps)+3)
	middle := len(reach) / 2
	trace := [][]int32{}
	for d := 0; d <= min(n+m, mostSteps); d++ {
		for k := -d; k <= d; k += 2 {
			x := step(reach, middle, k, d)
			for int(x) < n && int(x)-k < m && a[x].text == b[int(x)-k].text {
				x++
			}
			reach[middle+k] = x
			if int(x) >= n && int(x)-k >= m {
				trace = append(trace, append([]int32(nil), reach[middle-d:middle+d+1]...))
				return back(trace, n, m)
			}
		}
		trace = append(trace, append([]int32(nil), reach[middle-d:middle+d+1]...))
	}
	return []hunk{{0, n, 0, m}}
}

func step(reach []int32, middle, k, d int) int32 {
	switch {
	case d == 0:
		return 0
	case k == -d || k != d && reach[middle+k-1] < reach[middle+k+1]:
		return reach[middle+k+1]
	}
	return reach[middle+k-1] + 1
}

func back(trace [][]int32, x, y int) []hunk {
	out := []hunk{}
	for d := len(trace) - 1; d > 0; d-- {
		before := trace[d-1]
		at := func(k int) int32 { return before[k+d-1] }
		k := x - y
		down := k == -d || k != d && at(k-1) < at(k+1)
		one := hunk{}
		if down {
			px := int(at(k + 1))
			one = hunk{px, px, px - k - 1, px - k}
		} else {
			px := int(at(k - 1))
			one = hunk{px, px + 1, px - k + 1, px - k + 1}
		}
		x, y = one.a1, one.b1
		if len(out) > 0 && out[len(out)-1].a1 == one.a2 && out[len(out)-1].b1 == one.b2 {
			out[len(out)-1].a1, out[len(out)-1].b1 = one.a1, one.b1
			continue
		}
		out = append(out, one)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
