package main

import (
	"bytes"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSplitGivesEachCoreItsOwnPart(t *testing.T) {
	xs := newArray(100)
	parts := split(xs, 3)
	if len(parts) != 3 {
		t.Fatalf("%d parts, want 3", len(parts))
	}
	for i, p := range parts {
		if len(p) != 32 { // 33 rounded down to whole passes of the kernel
			t.Errorf("part %d has %d elements, want 32", i, len(p))
		}
		if &p[0] != &xs[i*32] {
			t.Errorf("part %d does not start where part %d ends", i, i-1)
		}
	}
}

func TestTogetherDoesEveryPartEveryTime(t *testing.T) {
	parts := [][]float64{newArray(16), newArray(32), newArray(64)}
	const rounds, repeat = 2, 5
	want := 0.0
	for _, p := range parts {
		for range repeat {
			want += kernel(p, rounds)
		}
	}
	if got := together(parts, summing(rounds), repeat); math.Abs(got-want) > 1e-9*want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRunWithCores(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Skip("needs two cores")
	}
	tooMany := strconv.Itoa(runtime.GOMAXPROCS(0) + 1)
	tests := []struct {
		args string
		want string
		ok   bool
	}{
		{"-cores 1", "one core:", true},
		{"-cores 2", "2 cores together:", true},
		{"-cores 2 -check", "most", true},
		{"-cores 0", "", false},
		{"-cores -1", "", false},
		{"-cores " + tooMany, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			var out bytes.Buffer
			err := run(strings.Fields(tt.args), &out, tiny)
			if (err == nil) != tt.ok {
				t.Fatalf("err = %v", err)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Fatalf("missing %q in %q", tt.want, out.String())
			}
		})
	}
}

func TestAtOnceRunsEveryWorkerTogether(t *testing.T) {
	// Each worker waits for all the others. Run one after another, the first
	// would wait forever.
	const workers = 4
	var here sync.WaitGroup
	here.Add(workers)
	done := make(chan struct{})
	go func() {
		atOnce(workers, func(int) {
			here.Done()
			here.Wait()
		})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the workers did not all run at once")
	}
}
