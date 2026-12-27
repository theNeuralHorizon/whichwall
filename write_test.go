package main

import (
	"bytes"
	"math"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Reads and writes can overlap, as memory and compute can: a loop takes at
// least the longest of the three, and at most all of them one after another.
func TestJudgePricesWritesAtTheWriteSpeed(t *testing.T) {
	m := Machine{BytesPerNs: 16, WriteBytesPerNs: 4, FlopsPerNs: 8}
	v := Judge(m, Loop{Bytes: 8, Written: 8, Flops: 8})
	if v.MemNs != 2 || v.LimitNs != 2 || v.MostNs != 0.5+2+1 || v.Wall != Memory {
		t.Fatalf("got %+v", v)
	}
	if !strings.Contains(v.String(), "writes") {
		t.Fatalf("does not say what the writes cost: %s", v)
	}
}

func TestStoringLoopsDoTheWorkTheyCount(t *testing.T) {
	const n = 3*lanes + 1 // the odd element at the end is left alone
	start := func() []float64 {
		xs := make([]float64, n)
		for i := range xs {
			xs[i] = float64(i)
		}
		return xs
	}
	filled, copied, updated, from := start(), start(), start(), start()
	for i := range from {
		from[i] += 100
	}
	fill(filled, 7)
	copyOver(copied, from)
	update(updated)
	for i := range n {
		f, c, u := 7.0, float64(i)+100, float64(i)*scale+shift
		if i >= 3*lanes {
			f, c, u = float64(i), float64(i), float64(i)
		}
		if filled[i] != f || copied[i] != c || math.Abs(updated[i]-u) > 1e-12 {
			t.Fatalf("element %d: %v %v %v, want %v %v %v", i, filled[i], copied[i], updated[i], f, c, u)
		}
	}
}

// The library routines for clearing and copying memory use other instructions
// than a loop does, and can be much faster. The limit is for loops.
func TestStoringLoopsStayLoops(t *testing.T) {
	out, err := exec.Command("go", "build", "-gcflags=-S", "-o", filepath.Join(t.TempDir(), "whichwall"), ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	for _, name := range []string{"fill", "copyOver", "update"} {
		_, body, found := strings.Cut(string(out), "main."+name+" STEXT")
		body, _, _ = strings.Cut(body, " STEXT ")
		if !found {
			t.Fatalf("cannot find %s in the compiler output", name)
		}
		if calls := regexp.MustCompile(`runtime\.(memclr|memmove|duff)\w*`).FindAllString(body, -1); len(calls) > 0 {
			t.Errorf("%s calls %q", name, calls)
		}
	}
}

func TestRunWithWrites(t *testing.T) {
	tests := []struct {
		args string
		want string
		ok   bool
	}{
		{"", "writing", true},
		{"-written 8", "wall:", true},
		{"-written 8 -ns 3", "wall:", true},
		{"-check", "copy", true},
		{"-check", "update", true},
		{"-written -1", "", false},
		{"-written Inf", "", false},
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

func TestALoopInsideItsRangeIsNotCalledNeither(t *testing.T) {
	// Range 1 to 3 ns. Twice the limit is 2, which the top of the range passes.
	m := Machine{BytesPerNs: 10, WriteBytesPerNs: 10, FlopsPerNs: 5}
	l := Loop{Bytes: 10, Written: 10, Flops: 5, Ns: 2.5}
	if v := Judge(m, l); v.Wall == Neither {
		t.Fatalf("%.1f ns is inside %v to %v: %s", l.Ns, v.LimitNs, v.MostNs, v)
	}
	l.Ns = 3.5
	if v := Judge(m, l); v.Wall != Neither {
		t.Fatalf("got %s past the top of the range", v.Wall)
	}
}

func TestReadsCanBeTheLongerHalfOfMemory(t *testing.T) {
	m := Machine{BytesPerNs: 4, WriteBytesPerNs: 16, FlopsPerNs: 8}
	if v := Judge(m, Loop{Bytes: 8, Written: 8}); v.MemNs != 2 || v.MostNs != 2.5 {
		t.Fatalf("got %+v", v)
	}
}

// A copy moves one element for every two in its array.
func TestStoringChecksDoWhatTheirRowsSay(t *testing.T) {
	want := map[string]Loop{
		"copy":   {Bytes: elementBytes, Written: elementBytes},
		"update": {Written: elementBytes, Flops: 2},
	}
	for _, c := range storingChecks {
		if c.loop != want[c.name] {
			t.Errorf("%s: priced as %+v", c.name, c.loop)
		}
		xs := make([]float64, 4*lanes)
		for i := range xs {
			xs[i] = float64(i + 2)
		}
		before := slices.Clone(xs)
		c.work(xs)
		changed := 0
		for i := range xs {
			if xs[i] != before[i] {
				changed++
			}
		}
		if got := float64(len(xs)) / float64(changed); got != c.perMoved {
			t.Errorf("%s: %v elements of the array for each one written, row says %v", c.name, got, c.perMoved)
		}
	}
	if len(storingChecks) != len(want) {
		t.Errorf("%d rows, want %d", len(storingChecks), len(want))
	}
}
