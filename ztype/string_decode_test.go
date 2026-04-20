package ztype_test

import (
	"bytes"
	"io"
	"runtime"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/woven-planet/go-zserio/zstream"
	"github.com/woven-planet/go-zserio/ztype"
)

func TestReadStringMemoryUsage(t *testing.T) {
	// Prepare a buffer with a 4-byte varsize encoding of 100_000_000.
	var buf bytes.Buffer
	w := zstream.NewWriter(&buf)
	ztype.WriteVarsize(w, 100_000_000) // 4 bytes
	ztype.WriteBool(w, true)
	w.Close()

	// We now try to read this as a string. This must trigger an error
	// because the array size does not match the available data.
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	reader := zstream.NewReader(bytes.NewReader(buf.Bytes()))
	if _, err := ztype.ReadString(reader); err != io.ErrUnexpectedEOF {
		t.Fatalf("No EOF error was raised when reading a string with an invalid size: %v", err)
	}
	runtime.ReadMemStats(&after)
	if after.Alloc > before.Alloc+10_000_000 {
		t.Errorf("unexpectedly high memory usage: before=%d, after=%d", before.Alloc, after.Alloc)
	}
}

func TestReadString(t *testing.T) {
	tests := map[string]struct {
		input []byte
		want  string
	}{
		"empty": {
			input: []byte{0x00},
			want:  "",
		},
		"ascii": {
			input: append([]byte{0x0c}, []byte("Hello, world")...),
			want:  "Hello, world",
		},
		"unicode": {
			input: append([]byte{0x0c}, []byte("Hellø! 🚀")...),
			want:  "Hellø! 🚀",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			r := zstream.NewReader(bytes.NewBuffer(test.input))
			got, err := ztype.ReadString(r)
			if err != nil {
				t.Fatalf("error reading string: %v", err)
			}
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("incorrect decoding: %s", diff)
			}
		})
	}
}
