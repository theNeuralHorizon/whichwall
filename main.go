// Command whichwall says whether memory or compute limits a loop on this machine.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"time"
)

func main() {
	config := Config{Array: 1 << 25, Budget: 500 * time.Millisecond} // 256 MB
	if err := run(os.Args[1:], os.Stdout, config); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "whichwall:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, config Config) error {
	var loop Loop
	flags := flag.NewFlagSet("whichwall", flag.ContinueOnError)
	flags.Float64Var(&loop.Bytes, "bytes", 0, "bytes one iteration moves to or from memory")
	flags.Float64Var(&loop.Flops, "flops", 0, "floating point adds and multiplies in one iteration")
	flags.Float64Var(&loop.Ns, "ns", 0, "measured nanoseconds per iteration, if you have them")
	check := flags.Bool("check", false, "test the predictions against real loops")
	cores := flags.Int("cores", 1, "cores running the loop at once; -ns is then wall time over all their iterations")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	for _, v := range []float64{loop.Bytes, loop.Flops, loop.Ns} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("-bytes, -flops and -ns must be zero or more")
		}
	}
	if *cores < 1 || *cores > runtime.GOMAXPROCS(0) {
		return fmt.Errorf("-cores must be from 1 to %d here", runtime.GOMAXPROCS(0))
	}
	described := loop.Bytes > 0 || loop.Flops > 0
	if loop.Ns > 0 && !described {
		return errors.New("-ns needs -bytes or -flops")
	}

	big := split(newArray(config.Array), *cores)
	m := calibrate(big, config.Budget)
	who := "one core"
	if *cores > 1 {
		who = fmt.Sprintf("%d cores together", *cores)
	}
	fmt.Fprintf(out, "%s: %.1f GB/s from memory, %.1f Gflop/s scalar\n", who, m.BytesPerNs, m.FlopsPerNs)
	fmt.Fprintf(out, "the walls meet at %.2f flops per byte\n", m.FlopsPerNs/m.BytesPerNs)
	if described {
		fmt.Fprintln(out, Judge(m, loop))
	}
	if *check {
		printCheck(out, m, big, config.Budget)
	}
	return nil
}

// printCheck times loops that were not used for calibration.
func printCheck(out io.Writer, m Machine, big [][]float64, budget time.Duration) {
	fmt.Fprintf(out, "\nIf the model fits, a loop lands between its limit and memory plus compute.\n%-12s %-8s %-10s %-10s %s\n", "flops/byte", "wall", "limit", "mem+comp", "measured")
	for _, rounds := range []int{1, 2, 4, 8, 32} {
		flops := float64(flopsPerElement(rounds))
		v := Judge(m, Loop{Bytes: elementBytes, Flops: flops})
		got := nsAcross(big, rounds, budget)
		fmt.Fprintf(out, "%-12.2f %-8s %-10.3f %-10.3f %.3f ns\n", flops/elementBytes, v.Wall,
			v.LimitNs, v.MemNs+v.ComputeNs, got)
	}
}
