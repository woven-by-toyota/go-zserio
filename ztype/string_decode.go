package ztype

import (
	zserio "github.com/woven-planet/go-zserio"
)

var maxInitialStringCapacityInt uint64 = 4096

// ReadString reads a string from the bitstream.
func ReadString(r zserio.Reader) (string, error) {
	_, data, err := safeReadBytes(r)
	return string(data), err
}
