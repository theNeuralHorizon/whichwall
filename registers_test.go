package main

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// The kernel must spend its time on memory and arithmetic. With 8 sums Go ran
// out of registers and sent one through the stack on every pass, so loops ran
// slower than the limits allow. Timing is too noisy for a test, so this one
// reads the compiled code.
func TestSumsStayInRegisters(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("reads amd64 assembly")
	}
	out, err := exec.Command("go", "build", "-gcflags=-S", "-o", filepath.Join(t.TempDir(), "whichwall"), ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	_, body, found := strings.Cut(string(out), "main.kernel STEXT")
	body, _, _ = strings.Cut(body, " STEXT ")
	if !found || !strings.Contains(body, "MULSD") {
		t.Fatal("cannot find the kernel in the compiler output")
	}
	if spills := regexp.MustCompile(`MOVSD\s+X\d+, .*\(SP\)`).FindAllString(body, -1); len(spills) > 0 {
		t.Fatalf("the kernel stores sums on the stack: %q", spills)
	}
}
