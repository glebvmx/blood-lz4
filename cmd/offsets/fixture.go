// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

const historySize = 128

var (
	history      = makeHistory()
	terminal     = [...]byte{0xf1, 0xf2, 0xf3, 0xf4, 0xf5}
	historySums  = prefixSums(history[:])
	terminalSums = prefixSums(terminal[:])
)

type fixture struct {
	offset, length      int
	path                string
	packedBytes         int
	packedHash, rawHash [sha256.Size]byte
}

func (f fixture) size() int {
	return historySize + f.length + len(terminal)
}

func (f fixture) overlap() bool {
	return f.length > f.offset
}

func makeHistory() [historySize]byte {
	var data [historySize]byte
	for i := range data {
		data[i] = byte(17 + 131*i)
	}
	return data
}

func prefixSums(data []byte) []uint64 {
	sums := make([]uint64, len(data)+1)
	for i, value := range data {
		sums[i+1] = sums[i] + uint64(value)
	}
	return sums
}

// Make exactly one match between a fixed literal prefix and terminal literals.
// All 128 history bytes differ, so the chosen suffix has no shorter period.
// A length of at least seven plus five final literals satisfies Strict.
func makeFixture(dir string, offset, length int) (fixture, []byte, error) {
	f := fixture{offset: offset, length: length}
	data := make([]byte, f.size())
	copy(data, history[:])
	period := history[historySize-offset:]
	for i := range data[historySize : historySize+length] {
		data[historySize+i] = period[i%offset]
	}
	copy(data[historySize+length:], terminal[:])

	matchField := length - 4
	packed := []byte{0xf0 | byte(min(matchField, 15))}
	packed = appendExtension(packed, historySize-15)
	packed = append(packed, data[:historySize]...)
	packed = append(packed, byte(offset), byte(offset>>8))
	if matchField >= 15 {
		packed = appendExtension(packed, matchField-15)
	}
	packed = append(packed, byte(len(terminal)<<4))
	packed = append(packed, terminal[:]...)

	f.path = filepath.Join(dir, fmt.Sprintf("offset-%d-match-%d.lz4", offset, length))
	f.packedBytes = len(packed)
	f.packedHash, f.rawHash = sha256.Sum256(packed), sha256.Sum256(data)
	if err := os.WriteFile(f.path, packed, 0o600); err != nil {
		return fixture{}, nil, err
	}
	return f, data, nil
}

func appendExtension(packed []byte, n int) []byte {
	for n >= 255 {
		packed = append(packed, 255)
		n -= 255
	}
	return append(packed, byte(n))
}

func (f fixture) sink(iterations uint64) uint64 {
	size := uint64(f.size())
	return iterations*size + (iterations/size)*f.sumFirst(f.size()) + f.sumFirst(int(iterations%size))
}

func (f fixture) sumFirst(n int) uint64 {
	if n <= historySize {
		return historySums[n]
	}
	match := min(f.length, n-historySize)
	start := historySize - f.offset
	periodSum := historySums[historySize] - historySums[start]
	partialSum := historySums[start+match%f.offset] - historySums[start]
	return historySums[historySize] + uint64(match/f.offset)*periodSum + partialSum + terminalSums[n-historySize-match]
}
