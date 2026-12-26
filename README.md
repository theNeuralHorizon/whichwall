# whichwall

A small Go command that says whether memory or compute is what limits a loop on this machine.

If a loop waits for memory, faster arithmetic will not help it. If it waits for arithmetic,
moving less data will not help. whichwall measures both limits on one core, then compares them
with what your loop does.

## use it

You need Go 1.26 or newer, and about 256 MB of free memory.

```
go install github.com/theNeuralHorizon/whichwall@latest
whichwall -bytes 8 -flops 1
```

For a loop that sums a large `[]float64`, that is 8 bytes and 1 addition per iteration. On an
Intel Core Ultra 7 255HX laptop running Windows, one run printed:

```
one core: 15.8 GB/s from memory, 6.8 Gflop/s scalar
the walls meet at 0.43 flops per byte
memory needs 0.507 ns, compute needs 0.146 ns per iteration
wall: memory
```

If you have timed the loop, add `-ns`. whichwall then says how close to the limit it runs, or
that neither wall explains the time.

## how far to trust it

`whichwall -check` times five loops that were not used to measure the limits. A loop should take
at least its larger limit, and at most memory time plus compute time.

Two sets of eight runs on that laptop, in normal use, gave 80 timings:

| day | inside the range | over it | under it |
|---|---|---|---|
| 2026-12-25 | 27 of 40 | 6, by up to 12% | 7, by up to 44% |
| 2026-12-26 | 24 of 40 | 12, by up to 40% | 4, by up to 14% |

Part of this is the machine changing speed. On the first day the compute limit came out at 6.7 to
6.9 Gflop/s in six runs, but in two of those a loop then ran at more than 11. The limits no longer
fit once the speed has changed. I do not know yet what makes it change.

On 2026-12-27 I tried to catch the change by timing a chain of integer steps next to every batch.
The laptop was on battery with the Balanced power plan. Over 16 runs the compute limit came out
between 5.2 and 13.2 Gflop/s, and 49 of 80 timings were in range. The chain time had moved by more
than 15% for 21 of the 31 misses, but also for 30 of the 49 hits. Scaling the compute limit by it
gave 52 of 80 in range. An earlier pass of the same method gave 37 with scaling against 50 without.
So this chain does not say which loops will miss. To repeat it, which takes about two minutes:

```
WHICHWALL_CLOCK=1 go test -run ClockBeside -v
```

In PowerShell, set `$env:WHICHWALL_CLOCK = "1"` first.

The timed loop also used to send one of its sums through the stack. At 0.6 to 1.1 flops per byte
that cost 14% to 38% on cached data, but only 2% to 6% on a large array, which is within the noise.
Fixing it did not visibly improve the predictions: on the second day the old loop got 27 of 40
inside the range. So the loops that run over their range are still not fully explained.

So use it to tell which wall is nearer, not to predict a time. Near the point where the walls
meet, treat the answer as "both".

## run the tests

```
go test ./...
```

The tests check the arithmetic, the verdicts, and that the timed loop keeps its sums in registers.
They do not check the speed of the machine.

## what is missing

- It measures one core. Several cores share memory bandwidth, so the memory wall comes sooner.
- The compute limit is what Go's scalar code reached in one multiply-and-add loop. It is not the
  peak of the CPU, and code that uses SIMD can beat it.
- The compute limit counts only adds and multiplies. Loads, loop counters and values that Go keeps
  on the stack take time too, so a loop can be slower than both limits explain.
- The memory limit is for reading in order. Writes and random access are slower.
- It does not choose a core. On CPUs with fast and slow cores, a run may land on either.
- You have to count the bytes and flops of your loop yourself.

## prior work

This is the roofline model, from Williams, Waterman and Patterson (2009).
[carm-roofline](https://github.com/champ-hub/carm-roofline) is a full tool for it, with SIMD,
cache levels and several cores.
