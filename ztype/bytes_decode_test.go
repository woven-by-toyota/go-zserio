package ztype_test

import (
	"bytes"
	"io"
	"runtime"
	"testing"

	"github.com/woven-planet/go-zserio/zstream"
	"github.com/woven-planet/go-zserio/ztype"
)

func TestReadBytesMemoryUsage(t *testing.T) {
	// Prepare a buffer with a 4-byte varsize encoding of 100_000_000.
	var buf bytes.Buffer
	w := zstream.NewWriter(&buf)
	ztype.WriteVarsize(w, 100_000_000) // 4 bytes
	ztype.WriteBool(w, true)
	w.Close()

	// We now try to read this as a bytes type. This must trigger an error
	// because the array size does not match the available data.
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	reader := zstream.NewReader(bytes.NewReader(buf.Bytes()))
	if _, err := ztype.ReadBytes(reader); err != io.ErrUnexpectedEOF {
		t.Fatalf("No EOF error was raised when reading a bytes type with an invalid size: %v", err)
	}
	runtime.ReadMemStats(&after)
	if after.Alloc > before.Alloc+10_000_000 {
		t.Errorf("unexpectedly high memory usage: before=%d, after=%d", before.Alloc, after.Alloc)
	}
}
