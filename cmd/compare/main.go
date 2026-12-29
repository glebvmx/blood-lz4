package main

import (
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

const observations = 20

var decoders = map[string][]string{
	"blood": {"normal", "strict"}, "rattle": {"normal", "strict"},
	"godec": {"normal"}, "cdec": {"normal"},
}

var columns = []string{
	"sequence", "repeat", "decoder", "mode", "workload", "bytes", "packed_bytes",
	"iterations", "warmup_iterations", "elapsed_ns", "sink", "allocations", "peak_rss_kib",
	"binary_bytes", "ns_per_block", "mib_per_s",
}

type fixtureID struct {
	kind string
	size int
}

type cell struct {
	fixtureID
	decoder string
	mode    string
}

type binary struct {
	File   string `json:"file"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type environment struct {
	TargetBatchNS     int64  `json:"target_batch_ns"`
	SamplesPerCase    int    `json:"samples_per_case"`
	Seed              uint64 `json:"seed"`
	CPU               int    `json:"cpu"`
	CPUModel          string `json:"cpu_model"`
	ThreadSiblings    string `json:"thread_siblings"`
	FrequencyGovernor string `json:"frequency_governor"`
	Kernel            string `json:"kernel"`
	Architecture      string `json:"architecture"`
	GoDriver          string `json:"go_driver"`
	PeakRSSMethod     string `json:"peak_rss_method"`
	SilesiaURL        string `json:"silesia_url"`
	SilesiaSHA256     string `json:"silesia_sha256"`
}

type fixture struct {
	Workload     string          `json:"workload"`
	Bytes        int             `json:"bytes"`
	PackedBytes  int             `json:"packed_bytes"`
	RawSHA256    string          `json:"raw_sha256"`
	PackedSHA256 string          `json:"packed_sha256"`
	Encoder      string          `json:"encoder"`
	Windows      []corpus.Window `json:"silesia_windows"`
}

type sample struct {
	Sequence    int     `json:"sequence"`
	Repeat      int     `json:"repeat"`
	Decoder     string  `json:"decoder"`
	Mode        string  `json:"mode"`
	Workload    string  `json:"workload"`
	Bytes       int     `json:"bytes"`
	PackedBytes int     `json:"packed_bytes"`
	Iterations  uint64  `json:"iterations"`
	Warmup      uint64  `json:"warmup_iterations"`
	ElapsedNS   uint64  `json:"elapsed_ns"`
	Sink        uint64  `json:"sink"`
	Allocations *uint64 `json:"allocations"`
	PeakRSSKiB  *int64  `json:"peak_rss_kib"`
	BinaryBytes int64   `json:"binary_bytes"`
}

type run struct {
	environment
	binaries map[string]binary
	fixtures map[fixtureID]fixture
	times    map[cell][]float64
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: compare BASELINE_DIR OPTIMIZED_DIR")
		os.Exit(1)
	}
	if err := compare(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compare(baselineDir, optimizedDir string) error {
	baseline, err := load(baselineDir)
	if err != nil {
		return fmt.Errorf("%s: %w", baselineDir, err)
	}
	optimized, err := load(optimizedDir)
	if err != nil {
		return fmt.Errorf("%s: %w", optimizedDir, err)
	}
	if baseline.environment != optimized.environment {
		return errors.New("benchmark environment or settings differ between runs")
	}
	for name, before := range baseline.binaries {
		after := optimized.binaries[name]
		if name != "blood" && before != after {
			return fmt.Errorf("control binary %s differs between runs", name)
		}
		if name == "blood" && before.SHA256 == after.SHA256 {
			return errors.New("Blood binary SHA-256 is unchanged between runs")
		}
	}
	for id, before := range baseline.fixtures {
		after := optimized.fixtures[id]
		if before.RawSHA256 != after.RawSHA256 || before.PackedSHA256 != after.PackedSHA256 ||
			before.PackedBytes != after.PackedBytes || before.Encoder != after.Encoder ||
			!slices.Equal(before.Windows, after.Windows) {
			return fmt.Errorf("fixture %s / %d B differs between runs", id.kind, id.size)
		}
	}
	writeReport(baseline, optimized)
	return nil
}

func load(dir string) (run, error) {
	payload, err := os.ReadFile(filepath.Join(dir, "raw.json"))
	if err != nil {
		return run{}, err
	}
	var raw struct {
		Environment struct {
			environment
			Binaries map[string]binary `json:"binaries"`
		} `json:"environment"`
		Fixtures []fixture `json:"fixtures"`
		Samples  []sample  `json:"samples"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return run{}, err
	}
	env := raw.Environment.environment
	if env.SamplesPerCase != observations || env.CPU < 0 || env.CPUModel == "" || env.TargetBatchNS <= 0 ||
		env.Kernel == "" || env.Architecture == "" || env.GoDriver == "" ||
		env.Seed != corpus.Seed || env.SilesiaURL != corpus.SilesiaURL || env.SilesiaSHA256 != corpus.SilesiaSHA256 {
		return run{}, errors.New("invalid environment, observation count or Silesia pin")
	}
	if len(raw.Environment.Binaries) != len(decoders) {
		return run{}, errors.New("invalid binary pin count")
	}
	for decoder := range decoders {
		pin := raw.Environment.Binaries[decoder]
		if pin.File != decoder || pin.Bytes <= 0 || !validSHA256(pin.SHA256) {
			return run{}, fmt.Errorf("invalid %s binary pin", decoder)
		}
	}
	fixtures := make(map[fixtureID]fixture, len(raw.Fixtures))
	for _, row := range raw.Fixtures {
		id := fixtureID{row.Workload, row.Bytes}
		if _, duplicate := fixtures[id]; duplicate ||
			!slices.Contains(corpus.Kinds, id.kind) || !slices.Contains(corpus.Sizes, id.size) ||
			row.PackedBytes <= 0 || !validSHA256(row.RawSHA256) || !validSHA256(row.PackedSHA256) || row.Encoder == "" {
			return run{}, fmt.Errorf("invalid or duplicate fixture %+v", id)
		}
		fixtures[id] = row
	}
	if len(fixtures) != len(corpus.Kinds)*len(corpus.Sizes) {
		return run{}, fmt.Errorf("got %d fixtures, expected %d", len(fixtures), len(corpus.Kinds)*len(corpus.Sizes))
	}
	times, err := validateSamples(dir, raw.Samples, fixtures, raw.Environment.Binaries)
	if err != nil {
		return run{}, err
	}
	return run{env, raw.Environment.Binaries, fixtures, times}, nil
}

func validSHA256(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32
}

func validateSamples(dir string, samples []sample, fixtures map[fixtureID]fixture, binaries map[string]binary) (map[cell][]float64, error) {
	var cellsPerFixture int
	for _, modes := range decoders {
		cellsPerFixture += len(modes)
	}
	total := len(fixtures) * cellsPerFixture * observations
	if len(samples) != total {
		return nil, fmt.Errorf("raw.json has %d rows, expected %d", len(samples), total)
	}
	file, err := os.Open(filepath.Join(dir, "raw.csv"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, columns) {
		return nil, errors.New("invalid raw.csv header")
	}
	times := make(map[cell][]float64)
	for index, row := range samples {
		key := cell{fixtureID{row.Workload, row.Bytes}, row.Decoder, row.Mode}
		fix, known := fixtures[key.fixtureID]
		if row.Sequence != index+1 || row.Repeat < 1 || row.Repeat > observations ||
			!known || !slices.Contains(decoders[row.Decoder], row.Mode) ||
			row.PackedBytes != fix.PackedBytes || row.BinaryBytes != binaries[row.Decoder].Bytes ||
			row.Iterations == 0 || row.Warmup < 3 || row.ElapsedNS == 0 ||
			(row.PeakRSSKiB != nil && *row.PeakRSSKiB <= 0) {
			return nil, fmt.Errorf("invalid raw.json sample %d", index+1)
		}
		values := times[key]
		if values == nil {
			values = make([]float64, observations)
			times[key] = values
		}
		if values[row.Repeat-1] != 0 {
			return nil, fmt.Errorf("duplicate observation %d in %+v", row.Repeat, key)
		}
		values[row.Repeat-1] = float64(row.ElapsedNS) / float64(row.Iterations)
		record, err := reader.Read()
		if err != nil || !slices.Equal(record, csvRecord(row, values[row.Repeat-1])) {
			return nil, fmt.Errorf("raw.csv line %d disagrees with raw.json sample %d", index+2, index+1)
		}
	}
	if _, err := reader.Read(); err != io.EOF {
		return nil, errors.New("unexpected trailing data in raw.csv")
	}
	return times, nil
}

func csvRecord(row sample, latency float64) []string {
	throughput := float64(row.Bytes) * 1e9 / (float64(1<<20) * latency)
	return []string{
		strconv.Itoa(row.Sequence), strconv.Itoa(row.Repeat), row.Decoder, row.Mode, row.Workload,
		strconv.Itoa(row.Bytes), strconv.Itoa(row.PackedBytes), strconv.FormatUint(row.Iterations, 10),
		strconv.FormatUint(row.Warmup, 10), strconv.FormatUint(row.ElapsedNS, 10), strconv.FormatUint(row.Sink, 10),
		optional(row.Allocations), optional(row.PeakRSSKiB), strconv.FormatInt(row.BinaryBytes, 10),
		strconv.FormatFloat(latency, 'f', 3, 64), strconv.FormatFloat(throughput, 'f', 3, 64),
	}
}

func optional[T uint64 | int64](value *T) string {
	if value == nil {
		return "N/A"
	}
	return fmt.Sprint(*value)
}

func writeReport(baseline, optimized run) {
	fmt.Print("# Blood optimization comparison\n\n")
	fmt.Printf("Each ratio is baseline median ns/block divided by optimized median ns/block. Values above 1 mean the optimized decoder was faster. Each median uses %d independent process observations.\n\n", observations)
	fmt.Println("| Workload | Block size | Normal speedup | Strict speedup |")
	fmt.Println("|---|---:|---:|---:|")
	var normal, strict []float64
	for _, kind := range corpus.Kinds {
		for _, size := range corpus.Sizes {
			key := cell{fixtureID{kind, size}, "blood", "normal"}
			normalRate := median(baseline.times[key]) / median(optimized.times[key])
			key.mode = "strict"
			strictRate := median(baseline.times[key]) / median(optimized.times[key])
			normal = append(normal, normalRate)
			strict = append(strict, strictRate)
			fmt.Printf("| %s | %s | %.3f× | %.3f× |\n", kind, sizeLabel(size), normalRate, strictRate)
		}
	}
	fmt.Print("\n| Mode | Min | Median | Max | Geometric mean |\n")
	fmt.Println("|---|---:|---:|---:|---:|")
	aggregate("Normal", normal)
	aggregate("Strict", strict)
}

func median(values []float64) float64 {
	slices.Sort(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}

func aggregate(mode string, values []float64) {
	var total float64
	for _, value := range values {
		total += math.Log(value)
	}
	geometricMean := math.Exp(total / float64(len(values)))
	middle := median(values)
	fmt.Printf("| %s | %.3f× | %.3f× | %.3f× | %.3f× |\n", mode, values[0], middle, values[len(values)-1], geometricMean)
}

func sizeLabel(size int) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%d MiB", size>>20)
	case size >= 1<<10:
		return fmt.Sprintf("%d KiB", size>>10)
	default:
		return fmt.Sprintf("%d B", size)
	}
}
