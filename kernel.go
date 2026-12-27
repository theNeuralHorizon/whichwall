package main

import "time"

const (
	lanes = 8 // independent sums, so one add does not wait for the last
	scale = 0.999999
	shift = 0.000001

	elementBytes = 8
	cachedLen    = 1024 // 8 KB, small enough for the first cache level
	peakRounds   = 16
)

// kernel adds every element to one of 8 sums, then does rounds of
// multiply-and-add on that sum. More rounds means more compute per byte.
// len(xs) must be a multiple of lanes.
//
// The loop ends at the bottom on purpose. With the test at the top, Go kept two
// registers for each sum, ran out, and sent one sum through the stack on every
// pass. That made a plain sum of cached data take 1.7 to 2.1 times as long.
func kernel(xs []float64, rounds int) float64 {
	var a, b, c, d, e, f, g, h float64
	if len(xs) < lanes {
		return 0
	}
	for {
		a += xs[0]
		b += xs[1]
		c += xs[2]
		d += xs[3]
		e += xs[4]
		f += xs[5]
		g += xs[6]
		h += xs[7]
		for range rounds {
			a = a*scale + shift
			b = b*scale + shift
			c = c*scale + shift
			d = d*scale + shift
			e = e*scale + shift
			f = f*scale + shift
			g = g*scale + shift
			h = h*scale + shift
		}
		if xs = xs[lanes:]; len(xs) < lanes {
			return a + b + c + d + e + f + g + h
		}
	}
}

func flopsPerElement(rounds int) int { return 1 + 2*rounds }

// sink keeps the compiler from deleting the kernel's work.
var sink float64

// minPass is long next to a clock tick, which was 0.5 to 1.7 milliseconds on a
// Windows laptop.
const minPass = 20 * time.Millisecond

// bestPasses times f in batches for about the budget, at least three times, and
// returns the size and shortest time of a batch. Other programs and slower cores
// can only add time, so the shortest one is closest to the limit.
//
// The batches double until even the shortest one takes atLeast. Trusting the
// first timing is not enough: another program can make a short batch look long.
func bestPasses(atLeast, budget time.Duration, f func()) (int, time.Duration) {
	for passes := 1; ; passes *= 2 {
		begin := time.Now()
		best := timePasses(passes, f)
		for more := 2; best >= atLeast && (more > 0 || time.Since(begin) < budget); more-- {
			best = min(best, timePasses(passes, f))
		}
		if best >= atLeast {
			return passes, best
		}
	}
}

func timePasses(passes int, f func()) time.Duration {
	start := time.Now()
	for range passes {
		f()
	}
	return time.Since(start)
}

// work is one pass of a loop over xs. It returns something that depends on the
// loop's result, if the loop stores nothing.
type work func(xs []float64) float64

func summing(rounds int) work {
	return func(xs []float64) float64 { return kernel(xs, rounds) }
}

// nsPerElement returns the best time per element over about the budget.
func nsPerElement(xs []float64, loop work, budget time.Duration) float64 {
	passes, best := bestPasses(min(minPass, budget), budget, func() { sink += loop(xs) })
	return float64(best.Nanoseconds()) / float64(passes*len(xs))
}

// Config sizes the measurements.
type Config struct {
	Array  int           // elements in the large array, which must not fit in cache
	Budget time.Duration // time spent on each measurement
}

func newArray(n int) []float64 {
	xs := make([]float64, n)
	for i := range xs {
		xs[i] = 1 // touch every page, or the system may map them all to one
	}
	return xs
}

// calibrate measures both limits with one core for each part of the large array.
func calibrate(big [][]float64, budget time.Duration) Machine {
	cached := make([][]float64, len(big))
	for i := range cached {
		cached[i] = newArray(cachedLen)
	}
	return Machine{
		BytesPerNs:      elementBytes / nsAcross(big, summing(0), budget),
		WriteBytesPerNs: elementBytes / nsAcross(big, filling, budget),
		FlopsPerNs:      float64(flopsPerElement(peakRounds)) / nsAcross(cached, summing(peakRounds), budget),
	}
}
