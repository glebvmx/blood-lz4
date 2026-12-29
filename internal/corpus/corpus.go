package corpus

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path"
)

const (
	SilesiaURL    = "https://codeload.github.com/MiloszKrajewski/SilesiaCorpus/tar.gz/3f3fa2cdbbb3795c903b74e774acb309e1360337"
	SilesiaSHA256 = "c214c03af8eaacbaa560e3dcd92cb1ce6598a6e28a27c33911ad2e7c9f5708ae"
	Seed          = 5603951536017935917
)

var Sizes = []int{64, 1 << 10, 4 << 10, 64 << 10, 1 << 20, 16 << 20}

var Kinds = []string{"zeroes", "repetitive", "random", "json", "logs", "silesia", "literal-heavy", "match-heavy"}

var members = []struct {
	name string
	size int
}{
	{"dickens", 10192446},
	{"mozilla", 51220480},
	{"mr", 9970564},
	{"nci", 33553445},
	{"ooffice", 6152192},
	{"osdb", 10085684},
	{"reymont", 6627202},
	{"samba", 21606400},
	{"sao", 7251944},
	{"webster", 41458703},
	{"x-ray", 8474240},
	{"xml", 5345280},
}

type Window struct {
	Member string `json:"member"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

type Silesia map[string][]byte

func LoadSilesia(filename string) (Silesia, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return nil, err
	}
	if actual := fmt.Sprintf("%x", hash.Sum(nil)); actual != SilesiaSHA256 {
		return nil, fmt.Errorf("Silesia SHA-256 %s, want %s", actual, SilesiaSHA256)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer compressed.Close()

	sizes := make(map[string]int, len(members))
	for _, member := range members {
		sizes[member.name+".zip"] = member.size
	}
	archive := tar.NewReader(compressed)
	silesia := make(Silesia, len(members))
	for {
		header, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		base := path.Base(header.Name)
		size, wanted := sizes[base]
		if !wanted {
			continue
		}
		name := base[:len(base)-len(".zip")]
		if _, exists := silesia[name]; exists {
			return nil, fmt.Errorf("duplicate archive member %s", name)
		}
		data, err := io.ReadAll(archive)
		if err != nil {
			return nil, err
		}
		data, err = extractMember(data, name, size)
		if err != nil {
			return nil, fmt.Errorf("Silesia member %s: %w", name, err)
		}
		silesia[name] = data
	}
	if len(silesia) != len(members) {
		return nil, fmt.Errorf("Silesia archive contains %d of %d expected members", len(silesia), len(members))
	}
	return silesia, nil
}

func extractMember(packed []byte, name string, size int) ([]byte, error) {
	zipped, err := zip.NewReader(bytes.NewReader(packed), int64(len(packed)))
	if err != nil {
		return nil, err
	}
	for _, file := range zipped.File {
		if path.Base(file.Name) != name {
			continue
		}
		if file.UncompressedSize64 != uint64(size) {
			return nil, fmt.Errorf("ZIP size %d, want %d", file.UncompressedSize64, size)
		}
		reader, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		return io.ReadAll(reader)
	}
	return nil, fmt.Errorf("missing ZIP entry %q", name)
}

func (s Silesia) Block(size int) ([]byte, []Window) {
	var windows []Window
	data := make([]byte, 0, size)
	random := rand.New(rand.NewPCG(Seed, uint64(size)))
	for index, member := range members {
		length := size / len(members)
		if index < size%len(members) {
			length++
		}
		offset := random.IntN(len(s[member.name]) - length + 1)
		data = append(data, s[member.name][offset:offset+length]...)
		windows = append(windows, Window{Member: member.name, Offset: offset, Length: length})
	}
	return data, windows
}

func Synthetic(kind string, size int) []byte {
	switch kind {
	case "zeroes":
		return make([]byte, size)
	case "repetitive":
		pattern := []byte("INFO queue=dispatch event=task-enqueued priority=normal\n")
		return bytes.Repeat(pattern, (size+len(pattern)-1)/len(pattern))[:size]
	case "random", "literal-heavy":
		seed := uint64(size)
		if kind == "literal-heavy" {
			seed++
		}
		random := rand.New(rand.NewPCG(Seed, seed))
		data := make([]byte, size)
		for offset := 0; offset < size; offset += 8 {
			binary.LittleEndian.PutUint64(data[offset:], random.Uint64())
		}
		return data
	case "json":
		return jsonBlock(size)
	case "logs":
		return logsBlock(size)
	case "match-heavy":
		data := bytes.Repeat([]byte{'M'}, size)
		copy(data[size-5:], "TAIL!")
		return data
	default:
		panic("unknown synthetic workload: " + kind)
	}
}

func jsonBlock(size int) []byte {
	levels := []string{"info", "debug", "warn", "error"}
	data := make([]byte, 0, size+128)
	data = append(data, '[')
	for index := 0; ; index++ {
		before := len(data)
		if index > 0 {
			data = append(data, ',')
		}
		data = fmt.Appendf(data, `{"id":%d,"level":"%s","bytes":%d,"path":"/v1/items"}`,
			index, levels[index%len(levels)], 512+index%1024)
		if len(data) >= size {
			data = data[:before]
			break
		}
	}
	data = append(data, ']')
	for len(data) < size {
		data = append(data, ' ')
	}
	return data
}

func logsBlock(size int) []byte {
	data := make([]byte, 0, size+128)
	for index := 0; len(data) < size; index++ {
		data = fmt.Appendf(data, "2026-12-01T12:%02d:%02dZ INFO worker pool=decode id=%06d node=%02d bytes=%d elapsed_us=%d\n",
			(index/60)%60, index%60, index, index%32, 64+index%2048, 5+(index*17)%129)
	}
	return data[:size]
}

func LiteralBlock(data []byte) []byte {
	length := len(data)
	block := make([]byte, 0, 2+length+length/255)
	block = append(block, byte(min(length, 15)<<4))
	if length >= 15 {
		block = appendLength(block, length-15)
	}
	return append(block, data...)
}

func MatchBlock(data []byte) []byte {
	match := len(data) - 6
	block := []byte{0x1f, data[0], 1, 0}
	block = appendLength(block, match-19)
	block = append(block, 0x50)
	return append(block, data[len(data)-5:]...)
}

func appendLength(block []byte, remaining int) []byte {
	for remaining >= 255 {
		block = append(block, 255)
		remaining -= 255
	}
	return append(block, byte(remaining))
}
