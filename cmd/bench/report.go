package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/blood-lz4/internal/corpus"
)

type group struct {
	workload string
	bytes    int
	decoder  string
	mode     string
}

type summary struct {
	group
	samples       int
	medianNS      float64
	p95NS         float64
	iqrNS         float64
	minNS         float64
	maxNS         float64
	medianMiBs    float64
	p95MiBs       float64
	allocPerBlock *float64
	peakRSSKiB    *int64
	binaryBytes   int64
}

var series = []struct {
	decoder string
	mode    string
	color   string
}{
	{"blood", "normal", "#2555a6"},
	{"blood", "strict", "#67a2d8"},
	{"rattle", "normal", "#8c2c76"},
	{"rattle", "strict", "#cc6aa5"},
	{"godec", "normal", "#19734d"},
	{"cdec", "normal", "#b66315"},
	{"rustdec", "normal", "#4b5563"},
}

func writeSampleHeader(writer *csv.Writer) error {
	return writer.Write([]string{
		"sequence", "repeat", "decoder", "mode", "workload", "bytes", "packed_bytes",
		"iterations", "warmup_iterations", "elapsed_ns", "sink", "allocations", "peak_rss_kib",
		"binary_bytes", "ns_per_block", "mib_per_s",
	})
}

func writeSample(writer *csv.Writer, row sample) error {
	err := writer.Write([]string{
		strconv.Itoa(row.Sequence), strconv.Itoa(row.Repeat), row.Decoder, row.Mode, row.Workload,
		strconv.Itoa(row.Bytes), strconv.Itoa(row.PackedBytes), strconv.FormatUint(row.Iterations, 10),
		strconv.FormatUint(row.Warmup, 10), strconv.FormatUint(row.ElapsedNS, 10), strconv.FormatUint(row.Sink, 10),
		optionalInt(row.Allocations), optionalInt(row.PeakRSSKiB), strconv.FormatInt(row.BinaryBytes, 10),
		number(row.nsPerBlock()), number(row.throughput()),
	})
	if err != nil {
		return err
	}
	writer.Flush()
	return writer.Error()
}

func optionalInt[T int64 | uint64](value *T) string {
	if value == nil {
		return "N/A"
	}
	return fmt.Sprint(*value)
}

func optionalNumber(value *float64) string {
	if value == nil {
		return "N/A"
	}
	return number(*value)
}

func number(value float64) string {
	return strconv.FormatFloat(value, 'f', 3, 64)
}

func writeReports(dir string, result runResult) error {
	file, err := os.Create(filepath.Join(dir, "raw.json"))
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	rows := summarize(result.Samples)
	if err := writeSummaryCSV(filepath.Join(dir, "summary.csv"), rows); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "summary.md"), []byte(summaryMarkdown(result.Environment, rows)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "throughput.svg"), []byte(plot(rows, "Median throughput (MiB/s)", true)), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "latency.svg"), []byte(plot(rows, "Median latency (ns/block)", false)), 0o644)
}

func summarize(samples []sample) []summary {
	groups := make(map[group][]sample)
	for _, sample := range samples {
		key := group{sample.Workload, sample.Bytes, sample.Decoder, sample.Mode}
		groups[key] = append(groups[key], sample)
	}
	var summaries []summary
	for _, kind := range corpus.Kinds {
		for _, size := range corpus.Sizes {
			for _, series := range series {
				key := group{kind, size, series.decoder, series.mode}
				if rows := groups[key]; len(rows) > 0 {
					summaries = append(summaries, summarizeGroup(key, rows))
				}
			}
		}
	}
	return summaries
}

func summarizeGroup(key group, samples []sample) summary {
	var latencies, rates, allocations []float64
	var peakRSS *int64
	for _, sample := range samples {
		latencies = append(latencies, sample.nsPerBlock())
		rates = append(rates, sample.throughput())
		if sample.Allocations != nil {
			allocations = append(allocations, float64(*sample.Allocations)/float64(sample.Iterations))
		}
		if sample.PeakRSSKiB != nil && (peakRSS == nil || *sample.PeakRSSKiB > *peakRSS) {
			peakRSS = sample.PeakRSSKiB
		}
	}
	slices.Sort(latencies)
	slices.Sort(rates)
	var allocPerBlock *float64
	if len(allocations) == len(samples) {
		slices.Sort(allocations)
		value := quantile(allocations, .5)
		allocPerBlock = &value
	}
	return summary{
		group: key, samples: len(samples),
		medianNS: quantile(latencies, .5), p95NS: p95(latencies),
		iqrNS: quantile(latencies, .75) - quantile(latencies, .25),
		minNS: latencies[0], maxNS: latencies[len(latencies)-1],
		medianMiBs: quantile(rates, .5), p95MiBs: p95(rates),
		allocPerBlock: allocPerBlock, peakRSSKiB: peakRSS, binaryBytes: samples[0].BinaryBytes,
	}
}

func quantile(sorted []float64, probability float64) float64 {
	index := float64(len(sorted)-1) * probability
	lower := int(index)
	upper := int(math.Ceil(index))
	return sorted[lower] + (index-float64(lower))*(sorted[upper]-sorted[lower])
}

func p95(sorted []float64) float64 {
	return sorted[(95*len(sorted)+99)/100-1]
}

func writeSummaryCSV(filename string, rows []summary) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write([]string{
		"workload", "bytes", "decoder", "mode", "samples", "median_ns_per_block", "p95_ns_per_block",
		"iqr_ns_per_block", "min_ns_per_block", "max_ns_per_block", "median_mib_per_s", "p95_mib_per_s",
		"median_allocations_per_block", "peak_rss_kib", "binary_bytes",
	}); err != nil {
		return err
	}
	for _, row := range rows {
		if err := writer.Write([]string{
			row.workload, strconv.Itoa(row.bytes), row.decoder, row.mode, strconv.Itoa(row.samples),
			number(row.medianNS), number(row.p95NS), number(row.iqrNS), number(row.minNS), number(row.maxNS),
			number(row.medianMiBs), number(row.p95MiBs), optionalNumber(row.allocPerBlock), optionalInt(row.peakRSSKiB),
			strconv.FormatInt(row.binaryBytes, 10),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return file.Close()
}

func summaryMarkdown(env environment, rows []summary) string {
	var out strings.Builder
	fmt.Fprintf(&out, "# LZ4 Block benchmark\n\n%d process observations per case and mode on CPU %d (%s).\n",
		env.SamplesPerCase, env.CPU, env.CPUModel)
	for _, kind := range corpus.Kinds {
		fmt.Fprintf(&out, "\n## %s\n\n", kind)
		out.WriteString("| Size | Decoder | Mode | Median ns/block | p95 ns/block | IQR ns/block | Median MiB/s | Allocations/block | Peak RSS KiB | Binary bytes |\n")
		out.WriteString("|---:|:---|:---|---:|---:|---:|---:|---:|---:|---:|\n")
		for _, row := range rows {
			if row.workload != kind {
				continue
			}
			fmt.Fprintf(&out, "| %s | %s | %s | %.3f | %.3f | %.3f | %.3f | %s | %s | %d |\n",
				sizeLabel(row.bytes), row.decoder, row.mode, row.medianNS, row.p95NS,
				row.iqrNS, row.medianMiBs, optionalNumber(row.allocPerBlock), optionalInt(row.peakRSSKiB), row.binaryBytes)
		}
	}
	return out.String()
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

func plot(rows []summary, title string, throughput bool) string {
	points := make(map[group]float64, len(rows))
	used := make(map[string]bool)
	minimum, maximum := math.Inf(1), math.Inf(-1)
	for _, row := range rows {
		value := row.medianNS
		if throughput {
			value = row.medianMiBs
		}
		points[row.group] = value
		used[row.decoder+"/"+row.mode] = true
		minimum = min(minimum, math.Log10(value))
		maximum = max(maximum, math.Log10(value))
	}
	minimum = math.Floor(minimum)
	maximum = max(minimum+1, math.Ceil(maximum))
	var out strings.Builder
	out.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1040 1070" role="img">`)
	fmt.Fprintf(&out, "<title>%s by workload and block size</title>\n", html.EscapeString(title))
	out.WriteString(`<rect width="1040" height="1070" fill="#fff"/><g font-family="sans-serif" fill="#20304a">`)
	fmt.Fprintf(&out, "<text x=\"40\" y=\"34\" font-size=\"22\" font-weight=\"bold\">%s</text>\n", html.EscapeString(title))
	legendX, legendStep := 42, 150
	if len(used) > 6 {
		legendStep = 138
	}
	for _, series := range series {
		name := series.decoder + "/" + series.mode
		if used[name] {
			fmt.Fprintf(&out, "<path d=\"M%d 58h20\" stroke=\"%s\" stroke-width=\"3\"/><text x=\"%d\" y=\"63\" font-size=\"13\">%s</text>\n",
				legendX, series.color, legendX+25, name)
			legendX += legendStep
		}
	}
	for index, kind := range corpus.Kinds {
		x := 75 + (index%2)*510
		y := 115 + (index/2)*242
		drawPanel(&out, kind, x, y, minimum, maximum, points)
	}
	out.WriteString("</g></svg>\n")
	return out.String()
}

func drawPanel(out *strings.Builder, kind string, x, y int, minimum, maximum float64, points map[group]float64) {
	const width, height = 414, 160
	yPosition := func(log float64) float64 {
		return float64(y) + (maximum-log)/(maximum-minimum)*height
	}
	xPosition := func(index int) float64 {
		return float64(x) + float64(index)*width/float64(len(corpus.Sizes)-1)
	}
	fmt.Fprintf(out, "<text x=\"%d\" y=\"%d\" font-size=\"16\" font-weight=\"bold\">%s</text>\n", x, y-14, kind)
	for tick := minimum; tick <= maximum; tick++ {
		position := yPosition(tick)
		fmt.Fprintf(out, "<line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#d4dbe5\"/><text x=\"%d\" y=\"%.1f\" font-size=\"10\" text-anchor=\"end\">%.3g</text>\n",
			x, position, x+width, position, x-7, position+4, math.Pow10(int(tick)))
	}
	for index, size := range corpus.Sizes {
		fmt.Fprintf(out, "<text x=\"%.1f\" y=\"%d\" font-size=\"11\" text-anchor=\"middle\">%s</text>\n",
			xPosition(index), y+height+18, sizeLabel(size))
	}
	for _, series := range series {
		var polyline []string
		for index, size := range corpus.Sizes {
			value, ok := points[group{kind, size, series.decoder, series.mode}]
			if !ok {
				continue
			}
			px, py := xPosition(index), yPosition(math.Log10(value))
			polyline = append(polyline, fmt.Sprintf("%.2f,%.2f", px, py))
			fmt.Fprintf(out, "<circle cx=\"%.2f\" cy=\"%.2f\" r=\"2.8\" fill=\"%s\"><title>%s/%s · %s · %.3f</title></circle>\n",
				px, py, series.color, series.decoder, series.mode, sizeLabel(size), value)
		}
		if len(polyline) > 1 {
			fmt.Fprintf(out, "<polyline points=\"%s\" fill=\"none\" stroke=\"%s\" stroke-width=\"1.6\" pointer-events=\"none\"/>\n",
				strings.Join(polyline, " "), series.color)
		}
	}
}
