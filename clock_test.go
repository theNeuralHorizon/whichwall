package main

import (
	"fmt"
	"math"
	"os"
	"testing"
	"time"
)

var chainSink uint64

// chain is a fixed run of integer steps, each waiting for the last. It touches
// no memory, so its time shows how fast the core is running just then.
func chain() {
	x := chainSink | 1
	for range 10_000_000 {
		x = x*6364136223846793005 + 1442695040888963407
	}
	chainSink = x
}

// besideChain is nsPerElement with the chain timed around every batch. It
// returns the best time per element and the chain time next to that batch.
func besideChain(xs []float64, rounds int, budget time.Duration) (ns, clock float64) {
	f := func() { sink += kernel(xs, rounds) }
	passes, _ := bestPasses(minPass, 0, f)
	best := time.Duration(math.MaxInt64)
	for i, begin := 0, time.Now(); i < 3 || time.Since(begin) < budget; i++ {
		before := timePasses(1, chain)
		got := timePasses(passes, f)
		after := timePasses(1, chain)
		if got < best {
			best, clock = got, float64(before+after)/2
		}
	}
	return float64(best.Nanoseconds()) / float64(passes*len(xs)), clock
}

// This is an experiment, not a test: it asks whether the loops that miss their
// range are the ones where the core changed speed. It takes about two minutes.
func TestClockBesideLoops(t *testing.T) {
	if os.Getenv("WHICHWALL_CLOCK") == "" {
		t.Skip("set WHICHWALL_CLOCK=1 to run this experiment")
	}
	const runs = 16
	budget := 900 * time.Millisecond // room for about as many batches as -check
	big := newArray(1 << 25)
	var total, in, inCorrected, over, under, missMoved, hitMoved int
	slowest, fastest := math.Inf(1), 0.0
	for range runs {
		memNs, _ := besideChain(big, 0, budget)
		peakNs, calClock := besideChain(newArray(cachedLen), peakRounds, budget)
		m := Machine{BytesPerNs: elementBytes / memNs, FlopsPerNs: float64(flopsPerElement(peakRounds)) / peakNs}
		slowest, fastest = min(slowest, m.FlopsPerNs), max(fastest, m.FlopsPerNs)
		for _, rounds := range []int{1, 2, 4, 8, 32} {
			v := Judge(m, Loop{Bytes: elementBytes, Flops: float64(flopsPerElement(rounds))})
			got, clock := besideChain(big, rounds, budget)
			ratio := clock / calClock
			compute := v.ComputeNs * ratio // only compute follows the clock
			hit := got >= v.LimitNs && got <= v.MemNs+v.ComputeNs
			moved := math.Abs(ratio-1) > 0.15
			total++
			switch {
			case hit:
				in++
			case got < v.LimitNs:
				under++
			default:
				over++
			}
			if moved && hit {
				hitMoved++
			} else if moved {
				missMoved++
			}
			if got >= max(v.MemNs, compute) && got <= v.MemNs+compute {
				inCorrected++
			}
		}
	}
	fmt.Printf("compute limit %.1f to %.1f Gflop/s over %d runs\n", slowest, fastest, runs)
	fmt.Printf("in range %d of %d, over %d, under %d\n", in, total, over, under)
	fmt.Printf("in range with compute scaled by the chain: %d of %d\n", inCorrected, total)
	fmt.Printf("chain moved over 15%%: %d of %d misses, %d of %d hits\n", missMoved, total-in, hitMoved, in)
}
