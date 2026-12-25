package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// tiny keeps tests fast. Its numbers mean nothing, so tests never judge them.
var tiny = Config{Array: 1 << 16, Budget: time.Millisecond}

func TestRun(t *testing.T) {
	tests := []struct {
		args string
		want string
		ok   bool
	}{
		{"", "GB/s", true},
		{"-bytes 8 -flops 2", "wall:", true},
		{"-check", "mem+comp", true},
		{"-bytes -1 -flops 2", "", false},
		{"-bytes NaN -flops 2", "", false},
		{"-ns 3", "", false},
		{"-nope", "", false},
		{"extra", "", false},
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
