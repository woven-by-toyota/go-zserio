package ztype

import (
	"bytes"
	"io"
	"os"
	"strconv"

	zserio "github.com/woven-planet/go-zserio"
)

var maxInitialBytesCapacityInt uint64 = 1024 * 100 // 100KB

// ReadBytes reads an zserio bytes type (variable size byte buffer) from a reader.
func ReadBytes(r zserio.Reader) (*BytesType, error) {
	byteSize, data, err := safeReadBytes(r)
	if err != nil {
		return nil, err
	}

	return &BytesType{
		ByteSize: byteSize,
		Buffer:   data,
	}, nil
}

func safeReadBytes(r zserio.Reader) (uint64, []byte, error) {
	byteSize, err := ReadVarsize(r)
	if err != nil {
		return 0, nil, err
	}

	// For small blobs that fit under our capacity limit we can directly read into
	// a buffer and return the result.
	if maxInitialBytesCapacityInt == 0 || byteSize <= maxInitialBytesCapacityInt {
		buf := make([]byte, byteSize)
		if _, err = io.ReadFull(r, buf); err != nil {
			return 0, nil, err
		}
		return byteSize, buf, nil
	}

	// For larger blobs where we do not know for sure the claimed size is correct we
	// read data in chunks of maxInitialBytesCapacityInt until we have read all data
	// or hit an error.
	blobSize := int64(byteSize)
	reader := io.LimitReader(r, blobSize)

	output := bytes.NewBuffer(make([]byte, 0, min(byteSize, maxInitialBytesCapacityInt)))
	buf := make([]byte, maxInitialBytesCapacityInt)

	remaining := blobSize
	var written int64
	for remaining > 0 && err == nil {
		written, err = io.CopyBuffer(output, reader, buf)
		if err != nil {
			return 0, nil, err
		}
		if written == 0 {
			return 0, nil, io.ErrUnexpectedEOF
		}
		remaining -= written
	}

	return byteSize, output.Bytes(), nil
}

func init() {
	maxLengthStr := os.Getenv("ZSERIO_MAX_INITIAL_BLOB_SIZE")
	if maxLengthStr != "" {
		n, err := strconv.ParseUint(maxLengthStr, 10, 64)
		if err != nil {
			panic(err)
		}
		maxInitialBytesCapacityInt = n
	}
}
