package main

import (
	"math"
	"testing"
	"time"
)

func TestKernelDoesTheWorkItCounts(t *testing.T) {
	xs := make([]float64, 32)
	for i := range xs {
		xs[i] = float64(i)
	}
	for rounds := range 4 {
		// A plain loop is the reference: 8 separate sums, one per lane.
		want := 0.0
		for lane := range lanes {
			sum := 0.0
			for i := lane; i < len(xs); i += lanes {
				sum += xs[i]
				for range rounds {
					sum = sum*scale + shift
				}
			}
			want += sum
		}
		if got := kernel(xs, rounds); math.Abs(got-want) > 1e-9 {
			t.Errorf("rounds %d: got %v, want %v", rounds, got, want)
		}
	}
	if got := kernel(make([]float64, lanes-1), 1); got != 0 {
		t.Errorf("too short for one pass: got %v, want 0", got)
	}
	if flopsPerElement(0) != 1 || flopsPerElement(3) != 7 {
		t.Error("wrong flop count")
	}
}

func TestTimedPassesAreLongEnoughForTheClock(t *testing.T) {
	// A coarse clock reads zero for a short pass, which once looked like
	// 33 million Gflop/s.
	const atLeast = 5 * time.Millisecond
	passes, took := bestPasses(atLeast, 0, func() { sink += kernel(make([]float64, lanes), 0) })
	if took < atLeast || passes < 2 {
		t.Fatalf("%d passes took %v, want at least %v", passes, took, atLeast)
	}
}

func TestAnInterruptionDoesNotPassForALongRun(t *testing.T) {
	// The sleep stands for another program taking the core during the first
	// timing. One pass then looked long enough, and later read as 0 ns.
	const atLeast = 5 * time.Millisecond
	calls := 0
	passes, _ := bestPasses(atLeast, 0, func() {
		if calls++; calls == 1 {
			time.Sleep(2 * atLeast)
		}
		sink += kernel(make([]float64, lanes), 0)
	})
	if passes < 2 {
		t.Fatalf("settled on %d pass, which is far shorter than %v", passes, atLeast)
	}
}
