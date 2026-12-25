package main

import (
	"slices"
	"time"
)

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
func kernel(xs []float64, rounds int) float64 {
	var a, b, c, d, e, f, g, h float64
	for ; len(xs) >= lanes; xs = xs[lanes:] {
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
	}
	return a + b + c + d + e + f + g + h
}

func flopsPerElement(rounds int) int { return 1 + 2*rounds }

// sink keeps the compiler from deleting the kernel's work.
var sink float64

// minPass is long next to a clock tick, which is about half a millisecond on
// some Windows machines.
const minPass = 20 * time.Millisecond

// passesLasting returns how many calls of f in a row take at least the given
// time, and how long they took.
func passesLasting(atLeast time.Duration, f func()) (int, time.Duration) {
	for passes := 1; ; passes *= 2 {
		if took := timePasses(passes, f); took >= atLeast {
			return passes, took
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

// nsPerElement returns the best time per element over about the budget, from at
// least three timings. Other programs and slower cores can only add time, so
// the best one is closest to the limit.
func nsPerElement(xs []float64, rounds int, budget time.Duration) float64 {
	work := func() { sink += kernel(xs, rounds) }
	passes, _ := passesLasting(min(minPass, budget), work)
	var times []time.Duration
	for begin := time.Now(); len(times) < 3 || time.Since(begin) < budget; {
		times = append(times, timePasses(passes, work))
	}
	return float64(slices.Min(times).Nanoseconds()) / float64(passes*len(xs))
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

// calibrate measures both limits on one core.
func calibrate(big []float64, budget time.Duration) Machine {
	return Machine{
		BytesPerNs: elementBytes / nsPerElement(big, 0, budget),
		FlopsPerNs: float64(flopsPerElement(peakRounds)) / nsPerElement(newArray(cachedLen), peakRounds, budget),
	}
}
