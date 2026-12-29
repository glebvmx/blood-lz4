// Command shape describes hash-verified inputs from a benchmark run.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/glebvmx/blood-lz4/internal/corpus"
	"github.com/pierrec/lz4/v4"
)

type fixture struct {
	Workload  string `json:"workload"`
	Size      int    `json:"bytes"`
	Packed    int    `json:"packed_bytes"`
	RawSHA    string `json:"raw_sha256"`
	PackedSHA string `json:"packed_sha256"`
}

type key struct {
	kind string
	size int
}

func (f fixture) filename() string {
	return fmt.Sprintf("%s-%d.lz4", f.Workload, f.Size)
}

type configuration struct {
	silesia string
	run     string
	out     string
	blocks  string
}

func main() {
	var cfg configuration
	flag.StringVar(&cfg.silesia, "silesia", ".work/silesia.tgz", "local pinned Silesia archive")
	flag.StringVar(&cfg.run, "run", "", "benchmark run directory containing raw.json")
	flag.StringVar(&cfg.out, "out", "", "directory for CSV and Markdown reports")
	flag.StringVar(&cfg.blocks, "blocks", ".work/blocks", "local directory for verified compressed blocks")
	flag.Parse()
	if cfg.run == "" || cfg.out == "" || cfg.blocks == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cfg configuration) error {
	reportPath := filepath.Join(cfg.run, "raw.json")
	expected, err := readFixtures(reportPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", reportPath, err)
	}
	silesia, err := corpus.LoadSilesia(cfg.silesia)
	if err != nil {
		return fmt.Errorf("load Silesia: %w", err)
	}
	stage, err := os.MkdirTemp("", "blood-lz4-shape-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	rows := make([]shape, 0, len(expected))
	for _, kind := range corpus.Kinds {
		for _, size := range corpus.Sizes {
			f, ok := expected[key{kind, size}]
			if !ok {
				return fmt.Errorf("%s: missing fixture for %s %d", reportPath, kind, size)
			}
			row, err := inspect(f, silesia, stage)
			if err != nil {
				return fmt.Errorf("%s: %w", f.filename(), err)
			}
			rows = append(rows, row)
		}
	}
	if err := os.MkdirAll(cfg.blocks, 0o755); err != nil {
		return err
	}
	for _, row := range rows {
		name := row.fixture.filename()
		if err := saveBlock(filepath.Join(stage, name), filepath.Join(cfg.blocks, name), row.fixture.PackedSHA); err != nil {
			return err
		}
	}
	if err := writeReports(cfg.out, rows); err != nil {
		return err
	}
	fmt.Printf("Verified %d input and compressed SHA-256 pairs against %s\n", len(rows), reportPath)
	fmt.Printf("Reports in %s. Local compressed blocks in %s.\n", cfg.out, cfg.blocks)
	return nil
}

func readFixtures(path string) (map[key]fixture, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var manifest struct {
		Environment struct {
			Seed          uint64 `json:"seed"`
			SilesiaSHA256 string `json:"silesia_sha256"`
		} `json:"environment"`
		Fixtures []fixture `json:"fixtures"`
	}
	if err := json.NewDecoder(file).Decode(&manifest); err != nil {
		return nil, err
	}
	if manifest.Environment.Seed != corpus.Seed || manifest.Environment.SilesiaSHA256 != corpus.SilesiaSHA256 {
		return nil, errors.New("benchmark seed or Silesia archive SHA-256 differs from corpus")
	}
	wantCount := len(corpus.Kinds) * len(corpus.Sizes)
	if len(manifest.Fixtures) != wantCount {
		return nil, fmt.Errorf("found %d fixtures, expected %d", len(manifest.Fixtures), wantCount)
	}
	fixtures := make(map[key]fixture, len(manifest.Fixtures))
	for _, f := range manifest.Fixtures {
		id := key{f.Workload, f.Size}
		if _, ok := fixtures[id]; ok {
			return nil, fmt.Errorf("duplicate fixture %q %d", id.kind, id.size)
		}
		fixtures[id] = f
	}
	return fixtures, nil
}

func inspect(f fixture, silesia corpus.Silesia, stage string) (shape, error) {
	var data []byte
	if f.Workload == "silesia" {
		data, _ = silesia.Block(f.Size)
	} else {
		data = corpus.Synthetic(f.Workload, f.Size)
	}
	packed, err := compress(f.Workload, data)
	if err != nil {
		return shape{}, err
	}
	if len(data) != f.Size || len(packed) != f.Packed {
		return shape{}, fmt.Errorf("raw bytes %d (expected %d), packed bytes %d (expected %d)", len(data), f.Size, len(packed), f.Packed)
	}
	if hash := fmt.Sprintf("%x", sha256.Sum256(data)); hash != f.RawSHA {
		return shape{}, fmt.Errorf("raw SHA-256 %s, expected %s", hash, f.RawSHA)
	}
	if hash := fmt.Sprintf("%x", sha256.Sum256(packed)); hash != f.PackedSHA {
		return shape{}, fmt.Errorf("packed SHA-256 %s, expected %s", hash, f.PackedSHA)
	}
	row, err := analyze(f, packed)
	if err != nil {
		return shape{}, err
	}
	if err := os.WriteFile(filepath.Join(stage, f.filename()), packed, 0o600); err != nil {
		return shape{}, err
	}
	return row, nil
}

// Use the same block encoders and fresh compressor as cmd/bench.makeFixture.
func compress(kind string, data []byte) ([]byte, error) {
	switch kind {
	case "literal-heavy":
		return corpus.LiteralBlock(data), nil
	case "match-heavy":
		return corpus.MatchBlock(data), nil
	default:
		var compressor lz4.Compressor
		dst := make([]byte, lz4.CompressBlockBound(len(data)))
		n, err := compressor.CompressBlock(data, dst)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, errors.New("compressor returned no raw LZ4 block")
		}
		return dst[:n], nil
	}
}

func saveBlock(source, target, wantHash string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		existing, err := os.ReadFile(target)
		if err != nil {
			return err
		}
		if hash := fmt.Sprintf("%x", sha256.Sum256(existing)); hash != wantHash {
			return fmt.Errorf("%s already exists with SHA-256 %s, expected %s", target, hash, wantHash)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(target)
		return err
	}
	if err := dst.Close(); err != nil {
		os.Remove(target)
		return err
	}
	return nil
}
