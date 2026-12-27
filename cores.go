package main

import (
	"sync"
	"time"
)

// minElements is how much each core does between starting and stopping, so
// that the cost of starting the goroutines stays small next to the work.
const minElements = 1 << 20

// split cuts xs into one part per core. The parts together are no larger than
// xs, so measuring more cores does not need more memory.
func split(xs []float64, cores int) [][]float64 {
	n := len(xs) / cores / lanes * lanes
	parts := make([][]float64, cores)
	for i := range parts {
		parts[i] = xs[i*n : (i+1)*n]
	}
	return parts
}

// atOnce runs work(0) to work(n-1), each in its own goroutine, and waits.
func atOnce(n int, work func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { work(i) })
	}
	wg.Wait()
}

// together runs the kernel over every part at the same time, repeat times each,
// and returns when the last one is done.
func together(parts [][]float64, rounds, repeat int) float64 {
	sums := make([]float64, len(parts))
	atOnce(len(parts), func(i int) {
		sum := 0.0
		for range repeat {
			sum += kernel(parts[i], rounds)
		}
		sums[i] = sum
	})
	total := 0.0
	for _, s := range sums {
		total += s
	}
	return total
}

// nsAcross returns the best wall time per element with one core per part, all
// running at once. With one part it is nsPerElement.
func nsAcross(parts [][]float64, rounds int, budget time.Duration) float64 {
	if len(parts) == 1 {
		return nsPerElement(parts[0], rounds, budget)
	}
	elements := 0
	for _, p := range parts {
		elements += len(p)
	}
	repeat := max(1, minElements/max(1, len(parts[0])))
	passes, best := bestPasses(min(minPass, budget), budget, func() { sink += together(parts, rounds, repeat) })
	return float64(best.Nanoseconds()) / float64(passes*repeat*elements)
}
