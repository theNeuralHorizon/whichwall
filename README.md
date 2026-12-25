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
one core: 9.4 GB/s from memory, 13.4 Gflop/s scalar
the walls meet at 1.42 flops per byte
memory needs 0.851 ns, compute needs 0.0747 ns per iteration
wall: memory
```

If you have timed the loop, add `-ns`. whichwall then says how close to the limit it runs, or
that neither wall explains the time.

## how far to trust it

`whichwall -check` times five loops that were not used to measure the limits. A loop should take
at least its larger limit, and at most memory time plus compute time.

Three runs on that laptop, in normal use, gave 15 timings. Only 7 were inside that range. The
worst took 34% longer than the top of it. Loops doing little arithmetic per byte, just before the
two walls meet, missed most often, and I do not know why yet. The compute limit also moved between
9.2 and 12.6 Gflop/s from run to run.

So use it to tell which wall is nearer, not to predict a time. Near the point where the walls
meet, treat the answer as "both".

## run the tests

```
go test ./...
```

The tests check the arithmetic and the verdicts. They do not check the speed of the machine.

## what is missing

- It measures one core. Several cores share memory bandwidth, so the memory wall comes sooner.
- The compute limit is what Go's scalar code reached in one multiply-and-add loop. It is not the
  peak of the CPU, and code that uses SIMD can beat it.
- The memory limit is for reading in order. Writes and random access are slower.
- It does not choose a core. On CPUs with fast and slow cores, a run may land on either.
- You have to count the bytes and flops of your loop yourself.

## prior work

This is the roofline model, from Williams, Waterman and Patterson (2009).
[carm-roofline](https://github.com/champ-hub/carm-roofline) is a full tool for it, with SIMD,
cache levels and several cores.
