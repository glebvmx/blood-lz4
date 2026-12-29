package main

import (
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

const observations = 30

type configuration struct {
	Decoder string `json:"decoder"`
	Mode    string `json:"mode"`
}

var configurations = []configuration{
	{"blood", "normal"}, {"blood", "strict"}, {"rattle", "normal"},
	{"rattle", "strict"}, {"godec", "normal"}, {"cdec", "normal"},
}

var csvHeader = []string{
	"sequence", "repeat", "decoder", "mode", "workload", "bytes", "packed_bytes",
	"iterations", "warmup_iterations", "elapsed_ns", "sink", "allocations", "peak_rss_kib",
	"binary_bytes", "ns_per_block", "mib_per_s",
}

type fixtureID struct {
	Workload string `json:"workload"`
	Bytes    int    `json:"bytes"`
}

type cell struct {
	fixtureID
	configuration
}

type fixture struct {
	fixtureID
	PackedBytes  int             `json:"packed_bytes"`
	RawSHA256    string          `json:"raw_sha256"`
	PackedSHA256 string          `json:"packed_sha256"`
	Encoder      string          `json:"encoder"`
	Windows      []corpus.Window `json:"silesia_windows,omitempty"`
}

type binary struct {
	File   string `json:"file"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type settings struct {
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

type environment struct {
	settings
	StartedUTC        time.Time         `json:"started_utc"`
	BenchmarkRevision string            `json:"benchmark_revision,omitempty"`
	DriverVCS         map[string]string `json:"driver_vcs,omitempty"`
	Binaries          map[string]binary `json:"binaries"`
}

type sample struct {
	cell
	Sequence    int     `json:"sequence"`
	Repeat      int     `json:"repeat"`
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
	environment environment
	fixtures    map[fixtureID]fixture
	batches     map[cell]*batch
}

type batch struct {
	iterations uint64
	sink       uint64
	latency    [observations]float64
}

func load(dir string, series []configuration) (run, error) {
	payload, err := os.ReadFile(filepath.Join(dir, "raw.json"))
	if err != nil {
		return run{}, err
	}
	var raw struct {
		Environment environment `json:"environment"`
		Fixtures    []fixture   `json:"fixtures"`
		Samples     []sample    `json:"samples"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return run{}, err
	}
	if err := validateEnvironment(raw.Environment, series); err != nil {
		return run{}, err
	}
	fixtures, err := indexFixtures(raw.Fixtures)
	if err != nil {
		return run{}, err
	}
	batches, err := validateSamples(dir, raw.Samples, fixtures, raw.Environment.Binaries, series)
	if err != nil {
		return run{}, err
	}
	return run{raw.Environment, fixtures, batches}, nil
}

func validateEnvironment(env environment, series []configuration) error {
	if env.StartedUTC.IsZero() || env.SamplesPerCase != observations || env.CPU < 0 ||
		env.TargetBatchNS <= 0 || env.CPUModel == "" || env.Kernel == "" || env.Architecture == "" ||
		env.GoDriver == "" || env.Seed != corpus.Seed ||
		env.SilesiaURL != corpus.SilesiaURL || env.SilesiaSHA256 != corpus.SilesiaSHA256 {
		return fmt.Errorf("invalid recording metadata, sample count or Silesia pin")
	}
	var names []string
	for _, config := range series {
		if !slices.Contains(names, config.Decoder) {
			names = append(names, config.Decoder)
		}
	}
	if len(env.Binaries) != len(names) {
		return fmt.Errorf("got %d binary pins, expected %d", len(env.Binaries), len(names))
	}
	for _, name := range names {
		pin := env.Binaries[name]
		if pin.File != name || pin.Bytes <= 0 || !validSHA256(pin.SHA256) {
			return fmt.Errorf("invalid %s binary pin", name)
		}
	}
	return nil
}

func validSHA256(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32
}

func indexFixtures(fixtures []fixture) (map[fixtureID]fixture, error) {
	if len(fixtures) != len(corpus.Kinds)*len(corpus.Sizes) {
		return nil, fmt.Errorf("got %d fixtures, expected %d", len(fixtures), len(corpus.Kinds)*len(corpus.Sizes))
	}
	index := make(map[fixtureID]fixture, len(fixtures))
	for _, item := range fixtures {
		id := item.fixtureID
		if _, duplicate := index[id]; duplicate ||
			!slices.Contains(corpus.Kinds, id.Workload) || !slices.Contains(corpus.Sizes, id.Bytes) ||
			item.PackedBytes <= 0 || item.Encoder == "" ||
			!validSHA256(item.RawSHA256) || !validSHA256(item.PackedSHA256) || !validWindows(item) {
			return nil, fmt.Errorf("invalid or duplicate fixture %s / %d B", id.Workload, id.Bytes)
		}
		index[id] = item
	}
	return index, nil
}

func validWindows(item fixture) bool {
	if item.Workload != "silesia" {
		return len(item.Windows) == 0
	}
	members := []string{"dickens", "mozilla", "mr", "nci", "ooffice", "osdb", "reymont", "samba", "sao", "webster", "x-ray", "xml"}
	if len(item.Windows) != len(members) {
		return false
	}
	for i, window := range item.Windows {
		length := item.Bytes / len(members)
		if i < item.Bytes%len(members) {
			length++
		}
		if window.Member != members[i] || window.Length != length || window.Offset < 0 {
			return false
		}
	}
	return true
}

func validateSamples(dir string, rows []sample, fixtures map[fixtureID]fixture, binaries map[string]binary, series []configuration) (map[cell]*batch, error) {
	expected := len(fixtures) * len(series) * observations
	if len(rows) != expected {
		return nil, fmt.Errorf("raw.json has %d rows, expected %d", len(rows), expected)
	}
	file, err := os.Open(filepath.Join(dir, "raw.csv"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, csvHeader) {
		return nil, fmt.Errorf("invalid raw.csv header")
	}
	batches := make(map[cell]*batch, len(fixtures)*len(series))
	for index, row := range rows {
		fix, known := fixtures[row.fixtureID]
		if row.Sequence != index+1 || row.Repeat < 1 || row.Repeat > observations ||
			!known || !slices.Contains(series, row.configuration) ||
			row.PackedBytes != fix.PackedBytes || row.BinaryBytes != binaries[row.Decoder].Bytes ||
			row.Iterations == 0 || row.Warmup != max(3, row.Iterations/4) || row.ElapsedNS == 0 ||
			(row.PeakRSSKiB != nil && *row.PeakRSSKiB <= 0) {
			return nil, fmt.Errorf("invalid raw.json sample %d", index+1)
		}
		values := batches[row.cell]
		if values == nil {
			values = &batch{iterations: row.Iterations, sink: row.Sink}
			batches[row.cell] = values
		}
		if values.latency[row.Repeat-1] != 0 || values.iterations != row.Iterations || values.sink != row.Sink {
			return nil, fmt.Errorf("duplicate repeat or inconsistent iteration count or checksum at sample %d", index+1)
		}
		latency := float64(row.ElapsedNS) / float64(row.Iterations)
		values.latency[row.Repeat-1] = latency
		record, err := reader.Read()
		if err != nil || !slices.Equal(record, row.csvRecord(latency)) {
			return nil, fmt.Errorf("raw.csv line %d disagrees with raw.json sample %d", index+2, index+1)
		}
	}
	if _, err := reader.Read(); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data in raw.csv")
	}
	return batches, nil
}

func (row sample) csvRecord(latency float64) []string {
	return []string{
		strconv.Itoa(row.Sequence), strconv.Itoa(row.Repeat), row.Decoder, row.Mode, row.Workload,
		strconv.Itoa(row.Bytes), strconv.Itoa(row.PackedBytes), strconv.FormatUint(row.Iterations, 10),
		strconv.FormatUint(row.Warmup, 10), strconv.FormatUint(row.ElapsedNS, 10), strconv.FormatUint(row.Sink, 10),
		optional(row.Allocations), optional(row.PeakRSSKiB), strconv.FormatInt(row.BinaryBytes, 10),
		strconv.FormatFloat(latency, 'f', 3, 64), strconv.FormatFloat(throughput(row.Bytes, latency), 'f', 3, 64),
	}
}

func optional[T int64 | uint64](value *T) string {
	if value == nil {
		return "N/A"
	}
	return fmt.Sprint(*value)
}

func validatePair(before, after run, bloodChanges bool) error {
	if before.environment.settings != after.environment.settings {
		return fmt.Errorf("benchmark machine metadata or settings differ")
	}
	for name, baseline := range before.environment.Binaries {
		candidate := after.environment.Binaries[name]
		if name == "blood" && bloodChanges {
			if baseline.SHA256 == candidate.SHA256 {
				return fmt.Errorf("Blood binary SHA-256 is unchanged")
			}
		} else if baseline != candidate {
			return fmt.Errorf("control binary %s differs", name)
		}
	}
	for id, baseline := range before.fixtures {
		candidate := after.fixtures[id]
		if baseline.RawSHA256 != candidate.RawSHA256 || baseline.PackedSHA256 != candidate.PackedSHA256 ||
			baseline.PackedBytes != candidate.PackedBytes || baseline.Encoder != candidate.Encoder ||
			!slices.Equal(baseline.Windows, candidate.Windows) {
			return fmt.Errorf("fixture %s / %d B differs", id.Workload, id.Bytes)
		}
	}
	for key, baseline := range before.batches {
		candidate := after.batches[key]
		if candidate == nil || (baseline.iterations == candidate.iterations && baseline.sink != candidate.sink) {
			return fmt.Errorf("block or checksum differs for %s %d B / %s %s", key.Workload, key.Bytes, key.Decoder, key.Mode)
		}
	}
	return nil
}
