package main

import "fmt"

// Machine is what one core managed in the calibration loops. Bytes per
// nanosecond is GB/s, and flops per nanosecond is Gflop/s.
type Machine struct {
	BytesPerNs float64
	FlopsPerNs float64
}

// Loop describes one iteration. Ns is its measured time, or 0 if unknown.
type Loop struct {
	Bytes float64
	Flops float64
	Ns    float64
}

// Wall is what stops a loop from going faster.
type Wall string

const (
	Memory  Wall = "memory"
	Compute Wall = "compute"
	Both    Wall = "both"
	Neither Wall = "neither"
	Beaten  Wall = "beaten"
)

const (
	closeCall = 1.2 // limits within this ratio count as equal
	// If memory and compute do not overlap at all, a loop takes the sum of the
	// two, which is at most twice the larger. Past that, something else is slow.
	farAbove = 2.0
	below    = 0.9 // faster than this share of the limit, the model does not fit
)

// Verdict says which wall a loop meets and how fast it could go.
type Verdict struct {
	Wall             Wall
	MemNs, ComputeNs float64
	LimitNs          float64
	Loop             Loop
}

// Judge takes the slower of the two limits as the wall. If the loop was timed,
// it also says whether that wall explains the time.
func Judge(m Machine, l Loop) Verdict {
	v := Verdict{MemNs: l.Bytes / m.BytesPerNs, ComputeNs: l.Flops / m.FlopsPerNs, Loop: l}
	v.LimitNs = max(v.MemNs, v.ComputeNs)
	switch {
	case l.Ns > 0 && l.Ns > v.LimitNs*farAbove:
		v.Wall = Neither
	case l.Ns > 0 && l.Ns < v.LimitNs*below:
		v.Wall = Beaten
	case v.LimitNs < closeCall*min(v.MemNs, v.ComputeNs):
		v.Wall = Both
	case v.MemNs > v.ComputeNs:
		v.Wall = Memory
	default:
		v.Wall = Compute
	}
	return v
}

func (v Verdict) String() string {
	s := fmt.Sprintf("memory needs %.3g ns, compute needs %.3g ns per iteration\n", v.MemNs, v.ComputeNs)
	switch v.Wall {
	case Neither:
		return s + fmt.Sprintf("wall: neither. It takes %.1fx the limit, so look at cache misses, branches or dependencies", v.Loop.Ns/v.LimitNs)
	case Beaten:
		return s + "wall: unknown. It is faster than this model allows, so its data may fit in cache or it may use SIMD"
	case Both:
		s += "wall: both, the two limits are about equal"
	default:
		s += "wall: " + string(v.Wall)
	}
	if v.Loop.Ns > 0 {
		s += fmt.Sprintf(". It runs at %.0f%% of the limit", 100*v.LimitNs/v.Loop.Ns)
	}
	return s
}
