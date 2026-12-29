package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/glebvmx/blood-lz4/internal/corpus"
	"github.com/pierrec/lz4/v4"
)

const maxIterations = 1 << 28

type config struct {
	cpu      int
	samples  int
	batch    time.Duration
	out      string
	binDir   string
	silesia  string
	only     string
	revision string
}

type binary struct {
	File   string `json:"file"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type runner struct {
	decoder string
	mode    string
	path    string
}

type launcher struct {
	taskset string
	time    string
	cpu     int
}

func (r runner) name() string {
	return r.decoder + "/" + r.mode
}

type fixture struct {
	Workload     string          `json:"workload"`
	Bytes        int             `json:"bytes"`
	PackedBytes  int             `json:"packed_bytes"`
	RawSHA256    string          `json:"raw_sha256"`
	PackedSHA256 string          `json:"packed_sha256"`
	Encoder      string          `json:"encoder"`
	Windows      []corpus.Window `json:"silesia_windows,omitempty"`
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

func (s sample) nsPerBlock() float64 {
	return float64(s.ElapsedNS) / float64(s.Iterations)
}

func (s sample) throughput() float64 {
	return float64(s.Bytes) * 1e9 / (float64(1<<20) * s.nsPerBlock())
}

type environment struct {
	StartedUTC            time.Time            `json:"started_utc"`
	TargetBatchNS         int64                `json:"target_batch_ns"`
	SamplesPerCase        int                  `json:"samples_per_case"`
	Seed                  uint64               `json:"seed"`
	CPU                   int                  `json:"cpu"`
	CPUModel              string               `json:"cpu_model"`
	ThreadSiblings        string               `json:"thread_siblings"`
	FrequencyGovernor     string               `json:"frequency_governor"`
	Kernel                string               `json:"kernel"`
	Architecture          string               `json:"architecture"`
	GoDriver              string               `json:"go_driver"`
	BenchmarkRevision     string               `json:"benchmark_revision,omitempty"`
	DriverVCS             map[string]string    `json:"driver_vcs,omitempty"`
	PeakRSSMethod         string               `json:"peak_rss_method"`
	SilesiaURL            string               `json:"silesia_url"`
	SilesiaSHA256         string               `json:"silesia_sha256"`
	Binaries              map[string]binary    `json:"binaries"`
}

type runResult struct {
	Environment environment `json:"environment"`
	Fixtures    []fixture   `json:"fixtures"`
	Samples     []sample    `json:"samples"`
}

type workload struct {
	kind string
	size int
}

func main() {
	var cfg config
	flag.IntVar(&cfg.cpu, "cpu", -1, "Linux logical CPU to pin every runner to")
	flag.IntVar(&cfg.samples, "samples", 20, "independent process observations per case and mode (at least 10)")
	flag.DurationVar(&cfg.batch, "batch", 12*time.Millisecond, "target duration per timed process observation")
	flag.StringVar(&cfg.out, "out", "", "new report directory")
	flag.StringVar(&cfg.binDir, "bin-dir", "bin", "directory containing compiled runners")
	flag.StringVar(&cfg.silesia, "silesia", "", "original pinned Silesia tar.gz archive")
	flag.StringVar(&cfg.only, "only", "", "comma-separated subset of blood,rattle,godec,cdec")
	flag.StringVar(&cfg.revision, "revision", "", "optional source revision to record alongside binary hashes")
	flag.Parse()
	if flag.NArg() != 0 || cfg.cpu < 0 || cfg.samples < 10 ||
		cfg.batch < time.Millisecond || cfg.batch > time.Second ||
		cfg.out == "" || cfg.silesia == "" {
		flag.Usage()
		os.Exit(1)
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cfg config) error {
	if runtime.GOOS != "linux" {
		return errors.New("benchmark CPU affinity and peak RSS require Linux")
	}
	taskset, err := exec.LookPath("taskset")
	if err != nil {
		return err
	}
	if output, err := exec.Command(taskset, "-c", strconv.Itoa(cfg.cpu), "true").CombinedOutput(); err != nil {
		return fmt.Errorf("CPU affinity check: %w: %s", err, output)
	}
	tools := launcher{taskset: taskset, cpu: cfg.cpu}
	rssMethod := "N/A"
	if output, err := exec.Command("time", "--version").Output(); err == nil && bytes.Contains(output, []byte("GNU Time")) {
		tools.time = "time"
		rssMethod = "GNU time %M (Linux child ru_maxrss, KiB)"
	}
	runners, binaries, err := selectRunners(cfg.binDir, cfg.only)
	if err != nil {
		return err
	}
	silesia, err := corpus.LoadSilesia(cfg.silesia)
	if err != nil {
		return fmt.Errorf("load Silesia: %w", err)
	}
	work, err := os.MkdirTemp("", "blood-lz4-bench-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := os.MkdirAll(filepath.Dir(cfg.out), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(cfg.out, 0o755); err != nil {
		return fmt.Errorf("create new report directory: %w", err)
	}
	raw, err := os.Create(filepath.Join(cfg.out, "raw.csv"))
	if err != nil {
		return err
	}
	defer raw.Close()
	csvRows := csv.NewWriter(raw)
	if err := writeSampleHeader(csvRows); err != nil {
		return err
	}
	result := runResult{Environment: describeEnvironment(cfg, binaries, rssMethod)}

	order := rand.New(rand.NewPCG(corpus.Seed, 1))
	var cases []workload
	for _, kind := range corpus.Kinds {
		for _, size := range corpus.Sizes {
			cases = append(cases, workload{kind, size})
		}
	}
	order.Shuffle(len(cases), func(i, j int) { cases[i], cases[j] = cases[j], cases[i] })
	for _, input := range cases {
		fmt.Fprintf(os.Stderr, "%s %d B\n", input.kind, input.size)
		if err := measureCase(cfg, input, runners, tools, work, silesia, order, csvRows, &result); err != nil {
			return fmt.Errorf("%s %d B: %w", input.kind, input.size, err)
		}
	}
	if err := raw.Close(); err != nil {
		return err
	}
	return writeReports(cfg.out, result)
}

func measureCase(cfg config, input workload, runners []runner, tools launcher, work string, silesia corpus.Silesia,
	order *rand.Rand, csvRows *csv.Writer, result *runResult) error {
	fix, data, packed, err := makeFixture(input, silesia)
	if err != nil {
		return err
	}
	result.Fixtures = append(result.Fixtures, fix)
	src := filepath.Join(work, "block.lz4")
	dst := filepath.Join(work, "decoded")
	if err := os.WriteFile(src, packed, 0o600); err != nil {
		return err
	}
	plan := slices.Clone(runners)
	iterCounts := make(map[string]uint64, len(plan))
	var spanSum uint64
	for _, value := range data {
		spanSum += uint64(value)
	}
	for _, runner := range plan {
		if err := verifyDecode(tools, runner, src, dst, data); err != nil {
			return err
		}
		iters, err := calibrate(tools, runner, src, data, spanSum, cfg.batch)
		if err != nil {
			return err
		}
		iterCounts[runner.name()] = iters
	}
	for repeat := 1; repeat <= cfg.samples; repeat++ {
		order.Shuffle(len(plan), func(i, j int) { plan[i], plan[j] = plan[j], plan[i] })
		for _, runner := range plan {
			iters := iterCounts[runner.name()]
			warmup := max(3, iters/4)
			row, err := timeRunner(tools, runner, src, data, spanSum, warmup, iters)
			if err != nil {
				return err
			}
			row.Sequence = len(result.Samples) + 1
			row.Repeat = repeat
			row.Workload = fix.Workload
			row.PackedBytes = fix.PackedBytes
			row.BinaryBytes = result.Environment.Binaries[runner.decoder].Bytes
			result.Samples = append(result.Samples, row)
			if err := writeSample(csvRows, row); err != nil {
				return err
			}
		}
	}
	return nil
}

func makeFixture(input workload, silesia corpus.Silesia) (fixture, []byte, []byte, error) {
	var data, packed []byte
	var windows []corpus.Window
	if input.kind == "silesia" {
		data, windows = silesia.Block(input.size)
	} else {
		data = corpus.Synthetic(input.kind, input.size)
	}
	encoder := "pierrec/lz4/v4@v4.2.0 Compressor.CompressBlock"
	switch input.kind {
	case "literal-heavy":
		packed = corpus.LiteralBlock(data)
		encoder = "single literal sequence"
	case "match-heavy":
		packed = corpus.MatchBlock(data)
		encoder = "offset-1 match with five final literals"
	default:
		var compressor lz4.Compressor
		packed = make([]byte, lz4.CompressBlockBound(len(data)))
		n, err := compressor.CompressBlock(data, packed)
		if err != nil {
			return fixture{}, nil, nil, err
		}
		if n == 0 {
			return fixture{}, nil, nil, errors.New("compressor returned no raw LZ4 block")
		}
		packed = packed[:n]
	}
	fix := fixture{
		Workload:     input.kind,
		Bytes:        len(data),
		PackedBytes:  len(packed),
		RawSHA256:    fmt.Sprintf("%x", sha256.Sum256(data)),
		PackedSHA256: fmt.Sprintf("%x", sha256.Sum256(packed)),
		Encoder:      encoder,
		Windows:      windows,
	}
	return fix, data, packed, nil
}

func selectRunners(dir, only string) ([]runner, map[string]binary, error) {
	selected := map[string]bool{}
	if only != "" {
		for _, name := range strings.Split(only, ",") {
			switch name {
			case "blood", "rattle", "godec", "cdec":
				selected[name] = true
			default:
				return nil, nil, fmt.Errorf("unknown runner %q", name)
			}
		}
	}
	var runners []runner
	binaries := make(map[string]binary)
	for _, name := range []string{"blood", "rattle", "godec", "cdec"} {
		if len(selected) > 0 && !selected[name] {
			continue
		}
		path, err := filepath.Abs(filepath.Join(dir, name))
		if err != nil {
			return nil, nil, err
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, nil, err
		}
		info, err := file.Stat()
		if err != nil {
			file.Close()
			return nil, nil, err
		}
		if !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
			file.Close()
			return nil, nil, fmt.Errorf("runner %s is not an executable file", path)
		}
		hash := sha256.New()
		_, err = io.Copy(hash, file)
		file.Close()
		if err != nil {
			return nil, nil, err
		}
		binaries[name] = binary{File: name, Bytes: info.Size(), SHA256: fmt.Sprintf("%x", hash.Sum(nil))}
		runners = append(runners, runner{name, "normal", path})
		if name == "blood" || name == "rattle" {
			runners = append(runners, runner{name, "strict", path})
		}
	}
	return runners, binaries, nil
}

func verifyDecode(tools launcher, r runner, src, dst string, expected []byte) error {
	if err := os.Remove(dst); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_, _, err := tools.invoke(r, "decode", r.mode, src, strconv.Itoa(len(expected)), dst)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		return fmt.Errorf("%s decode output: %w", r.name(), err)
	}
	if !bytes.Equal(data, expected) {
		return fmt.Errorf("%s decode bytes differ from fixture (%d bytes, want %d)", r.name(), len(data), len(expected))
	}
	return nil
}

func calibrate(tools launcher, r runner, src string, data []byte, spanSum uint64, batch time.Duration) (uint64, error) {
	for iterations := uint64(1); ; iterations = min(iterations*8, maxIterations) {
		measurement, err := timeRunner(tools, r, src, data, spanSum, max(3, iterations/4), iterations)
		if err != nil {
			return 0, err
		}
		if measurement.ElapsedNS >= uint64(batch/4) || iterations == maxIterations {
			estimate := math.Ceil(float64(iterations) * float64(batch) / float64(measurement.ElapsedNS))
			return uint64(min(max(estimate, 1), maxIterations)), nil
		}
	}
}

func timeRunner(tools launcher, r runner, src string, data []byte, spanSum, warmup, iters uint64) (sample, error) {
	fields, rss, err := tools.invoke(r, "bench", r.mode, src, strconv.Itoa(len(data)),
		strconv.FormatUint(warmup, 10), strconv.FormatUint(iters, 10))
	if err != nil {
		return sample{}, err
	}
	if len(fields) != 3 && len(fields) != 4 {
		return sample{}, fmt.Errorf("%s benchmark returned %d fields, want 3 or 4", r.name(), len(fields))
	}
	values := make([]uint64, len(fields))
	for i, field := range fields {
		values[i], err = strconv.ParseUint(field, 10, 64)
		if err != nil {
			return sample{}, fmt.Errorf("%s benchmark field %d: %w", r.name(), i+1, err)
		}
	}
	sink := expectedSink(data, spanSum, iters)
	if values[0] == 0 || values[1] != uint64(len(data)) || values[2] != sink {
		return sample{}, fmt.Errorf("%s benchmark reported %v, want nonzero time, size %d and sink %d", r.name(), values, len(data), sink)
	}
	var allocations *uint64
	if len(values) == 4 {
		allocations = &values[3]
	}
	return sample{
		Decoder: r.decoder, Mode: r.mode, Bytes: len(data), Iterations: iters, Warmup: warmup,
		ElapsedNS: values[0], Sink: values[2], Allocations: allocations, PeakRSSKiB: rss,
	}, nil
}

func expectedSink(data []byte, spanSum, iters uint64) uint64 {
	size := uint64(len(data))
	sum := size*iters + spanSum*(iters/size)
	for _, value := range data[:iters%size] {
		sum += uint64(value)
	}
	return sum
}

func (tools launcher) invoke(r runner, args ...string) ([]string, *int64, error) {
	const rssPrefix = "BENCH_RSS_KIB="
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	argv := []string{"-c", strconv.Itoa(tools.cpu)}
	if tools.time != "" && args[0] == "bench" {
		argv = append(argv, tools.time, "-q", "-f", rssPrefix+"%M")
	}
	argv = append(argv, r.path)
	cmd := exec.CommandContext(ctx, tools.taskset, append(argv, args...)...)
	cmd.Env = append(os.Environ(), "GOMAXPROCS=1", "LC_ALL=C")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("%s %s: %w: %s", r.name(), args[0], err, bytes.TrimSpace(stderr.Bytes()))
	}
	var rss *int64
	for _, line := range strings.Split(stderr.String(), "\n") {
		if field, ok := strings.CutPrefix(line, rssPrefix); ok {
			if value, err := strconv.ParseInt(field, 10, 64); err == nil && value > 0 {
				rss = &value
			}
		}
	}
	return strings.Fields(string(output)), rss, nil
}

func describeEnvironment(cfg config, binaries map[string]binary, rssMethod string) environment {
	cpuPath := fmt.Sprintf("/sys/devices/system/cpu/cpu%d", cfg.cpu)
	model := "N/A"
	cpuInfo, _ := os.ReadFile("/proc/cpuinfo")
	for _, line := range strings.Split(string(cpuInfo), "\n") {
		key, value, found := strings.Cut(line, ":")
		if found && strings.TrimSpace(key) == "model name" {
			model = strings.TrimSpace(value)
			break
		}
	}
	vcs := make(map[string]string)
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if strings.HasPrefix(setting.Key, "vcs.") {
				vcs[setting.Key] = setting.Value
			}
		}
	}
	return environment{
		StartedUTC: time.Now().UTC(), TargetBatchNS: cfg.batch.Nanoseconds(), SamplesPerCase: cfg.samples,
		Seed: corpus.Seed, CPU: cfg.cpu, CPUModel: model,
		ThreadSiblings:    systemValue(filepath.Join(cpuPath, "topology/thread_siblings_list")),
		FrequencyGovernor: systemValue(filepath.Join(cpuPath, "cpufreq/scaling_governor")),
		Kernel:            systemValue("/proc/sys/kernel/osrelease"), Architecture: runtime.GOARCH,
		GoDriver: runtime.Version(), BenchmarkRevision: cfg.revision, DriverVCS: vcs, PeakRSSMethod: rssMethod,
		SilesiaURL: corpus.SilesiaURL, SilesiaSHA256: corpus.SilesiaSHA256, Binaries: binaries,
	}
}

func systemValue(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "N/A"
	}
	return strings.TrimSpace(string(data))
}
