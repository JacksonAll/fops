package fileops

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// FuzzCombine checks the core property of combine for arbitrary inputs:
// the output is exactly a followed by b, and the inputs are unchanged.
//
// `go test` runs the seed corpus below; `make fuzz` explores further.
func FuzzCombine(f *testing.F) {
	f.Add([]byte("hello "), []byte("world"))
	f.Add([]byte{}, []byte{})
	f.Add([]byte("no trailing newline"), []byte("\n"))
	f.Add([]byte{0x00, 0xff}, []byte("\r\n\x00"))
	f.Add(bytes.Repeat([]byte("x"), 64*1024+1), []byte("y")) // larger than io.Copy's buffer

	f.Fuzz(func(t *testing.T, a, b []byte) {
		dir := t.TempDir()
		pa := filepath.Join(dir, "a")
		pb := filepath.Join(dir, "b")
		out := filepath.Join(dir, "out")
		if err := os.WriteFile(pa, a, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pb, b, 0o600); err != nil {
			t.Fatal(err)
		}

		if err := Default().Combine(pa, pb, out, Options{}); err != nil {
			t.Fatal(err)
		}

		got, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		want := append(append([]byte{}, a...), b...)
		if !bytes.Equal(got, want) {
			t.Fatalf("combine output (%d bytes) != a+b (%d bytes)", len(got), len(want))
		}
		if gotA, _ := os.ReadFile(pa); !bytes.Equal(gotA, a) {
			t.Fatal("input a was modified")
		}
		if gotB, _ := os.ReadFile(pb); !bytes.Equal(gotB, b) {
			t.Fatal("input b was modified")
		}
	})
}
