package main

// The loops here store to memory. Each moves 8 elements a pass, like kernel,
// and is written out so that Go does not replace it with a library routine.
// Elements past the last full pass are left alone.

// fill stores v in every element. It measures the write limit.
func fill(xs []float64, v float64) {
	for ; len(xs) >= lanes; xs = xs[lanes:] {
		p := (*[lanes]float64)(xs)
		p[0], p[1], p[2], p[3], p[4], p[5], p[6], p[7] = v, v, v, v, v, v, v, v
	}
}

// copyOver reads src and writes it over dst, which must be as long.
func copyOver(dst, src []float64) {
	for ; len(src) >= lanes && len(dst) >= lanes; dst, src = dst[lanes:], src[lanes:] {
		d, s := (*[lanes]float64)(dst), (*[lanes]float64)(src)
		d[0], d[1], d[2], d[3] = s[0], s[1], s[2], s[3]
		d[4], d[5], d[6], d[7] = s[4], s[5], s[6], s[7]
	}
}

// update changes every element where it is: one multiply and one add each.
func update(xs []float64) {
	for ; len(xs) >= lanes; xs = xs[lanes:] {
		p := (*[lanes]float64)(xs)
		p[0], p[1] = p[0]*scale+shift, p[1]*scale+shift
		p[2], p[3] = p[2]*scale+shift, p[3]*scale+shift
		p[4], p[5] = p[4]*scale+shift, p[5]*scale+shift
		p[6], p[7] = p[6]*scale+shift, p[7]*scale+shift
	}
}

// The stored value is 1, what newArray put there, so later loops see the same
// data.
func filling(xs []float64) float64 {
	fill(xs, 1)
	return 0
}

// copying copies the first half of xs over the second.
func copying(xs []float64) float64 {
	half := len(xs) / 2
	copyOver(xs[half:], xs[:half])
	return 0
}

func updating(xs []float64) float64 {
	update(xs)
	return 0
}
