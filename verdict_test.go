package main

import (
	"strings"
	"testing"
)

func TestJudge(t *testing.T) {
	m := Machine{BytesPerNs: 10, FlopsPerNs: 5}
	tests := []struct {
		name     string
		loop     Loop
		wall     Wall
		limitNs  float64
		contains string
	}{
		{"sum", Loop{Bytes: 8, Flops: 1}, Memory, 0.8, "memory"},
		{"polynomial", Loop{Bytes: 8, Flops: 40}, Compute, 8, "compute"},
		{"balanced", Loop{Bytes: 10, Flops: 5}, Both, 1, "both"},
		{"at the limit", Loop{Bytes: 8, Flops: 1, Ns: 0.9}, Memory, 0.8, "89%"},
		{"far from it", Loop{Bytes: 8, Flops: 1, Ns: 8}, Neither, 0.8, "10.0x"},
		{"too fast", Loop{Bytes: 8, Flops: 1, Ns: 0.1}, Beaten, 0.8, "faster"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Judge(m, tt.loop)
			if v.Wall != tt.wall || v.LimitNs != tt.limitNs {
				t.Fatalf("got %+v", v)
			}
			if !strings.Contains(v.String(), tt.contains) {
				t.Fatalf("%q does not mention %q", v, tt.contains)
			}
		})
	}
}
