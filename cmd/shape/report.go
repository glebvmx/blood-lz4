package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func writeReports(dir string, rows []shape) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	reports := []struct {
		name string
		rows [][]string
	}{
		{"shape.csv", shapeRows(rows)},
		{"distribution.csv", distributionRows(rows)},
		{"distances.csv", distanceRows(rows)},
		{"probes.csv", probeRows(rows)},
	}
	for _, report := range reports {
		if err := writeCSV(filepath.Join(dir, report.name), report.rows); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "summary.md"), []byte(markdown(rows)), 0o644)
}

func writeCSV(path string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(f)
	err = writer.WriteAll(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func shapeRows(rows []shape) [][]string {
	out := [][]string{{
		"workload", "decoded_bytes", "packed_bytes", "raw_sha256", "packed_sha256",
		"sequences", "match_sequences", "terminal_literal_bytes", "literal_bytes", "literal_pct_output_bytes",
		"match_bytes", "match_pct_output_bytes", "token_bytes", "offset_bytes", "literal_extension_bytes",
		"match_extension_bytes", "short_matches", "short_match_bytes", "long_matches", "long_match_bytes",
		"overlap_matches", "overlap_match_bytes", "offset_1_matches", "offset_1_match_bytes", "max_match_bytes", "max_distance",
		"snapshot_matches", "snapshot_match_bytes", "snapshot_literal_bytes", "snapshot_physical_store_bytes",
		"fill_matches", "fill_match_bytes", "seed_matches", "seed_match_bytes", "vector_matches",
		"vector_lanes_32b", "vector_match_bytes", "scalar_matches", "scalar_match_bytes",
	}}
	for _, r := range rows {
		c := r.copies
		p := r.probes[current]
		line := []string{r.Workload, itoa(r.Size), itoa(r.Packed), r.RawSHA, r.PackedSHA}
		line = append(line,
			itoa(r.sequences), itoa(r.matches.sequences), itoa(r.lastLiterals),
			itoa(r.literals), pct(r.literals, r.Size), itoa(r.matches.bytes), pct(r.matches.bytes, r.Size),
			itoa(r.sequences), itoa(2*r.matches.sequences), itoa(r.literalExtBytes), itoa(r.matchExtBytes),
			itoa(r.short.sequences), itoa(r.short.bytes), itoa(r.long.sequences), itoa(r.long.bytes),
			itoa(r.overlap.sequences), itoa(r.overlap.bytes), itoa(r.distance1.sequences), itoa(r.distance1.bytes),
			itoa(r.largestMatch), itoa(r.largestDistance), itoa(c.snapshot.sequences), itoa(c.snapshot.bytes),
			itoa(p.literalBytes), itoa(48*p.hits), itoa(c.fill.sequences), itoa(c.fill.bytes),
			itoa(c.seed.sequences), itoa(c.seed.bytes), itoa(c.vector.sequences),
			itoa(c.vectorLanes), itoa(c.vector.bytes), itoa(c.scalar.sequences), itoa(c.scalar.bytes),
		)
		out = append(out, line)
	}
	return out
}

func distributionRows(rows []shape) [][]string {
	out := [][]string{{
		"workload", "decoded_bytes", "dimension", "bucket", "sequences", "logical_bytes",
		"within_dimension_pct_sequences", "within_dimension_pct_bytes", "pct_output_bytes",
	}}
	for _, r := range rows {
		add := func(dim, bucket string, c count, sequenceDenom, byteDenom int) {
			out = append(out, []string{
				r.Workload, itoa(r.Size), dim, bucket, itoa(c.sequences), itoa(c.bytes),
				pct(c.sequences, sequenceDenom), pct(c.bytes, byteDenom), pct(c.bytes, r.Size),
			})
		}
		for i, b := range literalBands {
			add("literal-length", b.name, r.literalSizes[i], r.sequences, r.literals)
		}
		for i, b := range matchBands {
			add("match-length", b.name, r.matchSizes[i], r.matches.sequences, r.matches.bytes)
		}
		for i, b := range offsetBands {
			add("offset", b.name, r.offsets[i], r.matches.sequences, r.matches.bytes)
		}
		add("match-width", "short-4-to-32", r.short, r.matches.sequences, r.matches.bytes)
		add("match-width", "long-33-plus", r.long, r.matches.sequences, r.matches.bytes)
		add("match-overlap", "overlap", r.overlap, r.matches.sequences, r.matches.bytes)
		independent := count{r.matches.sequences - r.overlap.sequences, r.matches.bytes - r.overlap.bytes}
		add("match-overlap", "non-overlap", independent, r.matches.sequences, r.matches.bytes)
		for i, outcome := range outcomeNames {
			add("current-probe-outcome", outcome, r.currentOutcomes[i], r.sequences, r.Size)
		}
		paths := []struct {
			name string
			c    count
		}{
			{"short-snapshot", r.copies.snapshot}, {"distance-1-fill", r.copies.fill},
			{"seed-copy", r.copies.seed}, {"expansion-vector", r.copies.vector}, {"scalar-tail", r.copies.scalar},
		}
		for _, path := range paths {
			add("current-match-copy-stage", path.name, path.c, r.matches.sequences, r.matches.bytes)
		}
	}
	return out
}

type distanceCount struct {
	distance int
	count
}

func topDistances(r shape, byBytes bool, limit int) []distanceCount {
	distances := make([]distanceCount, 0, len(r.distances))
	for d, c := range r.distances {
		distances = append(distances, distanceCount{d, c})
	}
	sort.Slice(distances, func(i, j int) bool {
		a, b := distances[i], distances[j]
		if byBytes && a.bytes != b.bytes {
			return a.bytes > b.bytes
		}
		if a.sequences != b.sequences {
			return a.sequences > b.sequences
		}
		if a.bytes != b.bytes {
			return a.bytes > b.bytes
		}
		return a.distance < b.distance
	})
	return distances[:min(limit, len(distances))]
}

func distanceRows(rows []shape) [][]string {
	out := [][]string{{
		"workload", "decoded_bytes", "rank_by", "rank", "distance",
		"matches", "match_bytes", "pct_matches", "pct_match_bytes",
	}}
	for _, r := range rows {
		for i, name := range []string{"frequency", "bytes"} {
			for rank, d := range topDistances(r, i == 1, 10) {
				out = append(out, []string{
					r.Workload, itoa(r.Size), name, itoa(rank + 1), itoa(d.distance), itoa(d.sequences), itoa(d.bytes),
					pct(d.sequences, r.matches.sequences), pct(d.bytes, r.matches.bytes),
				})
			}
		}
	}
	return out
}

func probeRows(rows []shape) [][]string {
	out := [][]string{{
		"workload", "decoded_bytes", "variant", "attempts", "hits", "additional_hits_vs_current",
		"overlap_hits", "distance_1_hits", "hit_literal_bytes", "hit_match_bytes",
		"hit_pct_of_attempts", "hit_pct_of_all_sequences", "hit_pct_of_match_sequences",
		"hit_pct_of_match_bytes", "hit_pct_of_output_bytes",
	}}
	for _, r := range rows {
		for i, p := range r.probes {
			out = append(out, []string{
				r.Workload, itoa(r.Size), probeNames[i], itoa(p.attempts), itoa(p.hits),
				itoa(p.hits - r.probes[current].hits), itoa(p.overlapHits), itoa(p.distance1Hits),
				itoa(p.literalBytes), itoa(p.matchBytes), pct(p.hits, p.attempts),
				pct(p.hits, r.sequences), pct(p.hits, r.matches.sequences),
				pct(p.matchBytes, r.matches.bytes), pct(p.literalBytes+p.matchBytes, r.Size),
			})
		}
	}
	return out
}

func markdown(rows []shape) string {
	targets := make([]shape, 0, 4)
	for _, workload := range []string{"repetitive", "silesia", "logs", "json"} {
		for _, row := range rows {
			if row.Workload == workload && row.Size == 1<<20 {
				targets = append(targets, row)
				break
			}
		}
	}
	var b strings.Builder
	b.WriteString("# Raw LZ4 block composition\n\n")
	fmt.Fprintf(&b, "All %d raw and compressed SHA-256 pairs matched the benchmark manifest. The tables show the four 1 MiB inputs.\n\n", len(rows))
	b.WriteString("| Workload | Sequences | Matches | Short / long matches | Literal bytes | Short match bytes | Long match bytes | Overlap matches / match bytes | Most frequent offsets |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |\n")
	for _, r := range targets {
		fmt.Fprintf(&b, "| %s | %d | %d | %d / %d | %s%% | %s%% | %s%% | %s%% / %s%% | %s |\n",
			r.Workload, r.sequences, r.matches.sequences, r.short.sequences, r.long.sequences,
			pct(r.literals, r.Size), pct(r.short.bytes, r.Size), pct(r.long.bytes, r.Size),
			pct(r.overlap.sequences, r.matches.sequences), pct(r.overlap.bytes, r.matches.bytes), describeDistances(r))
	}

	b.WriteString("\nShort matches have lengths 4 through 32. The next table gives each probe's modeled hit percentage over all sequences and over all decoded bytes, in that order. The byte numerator includes the literals and match from each hit.\n\n")
	b.WriteString("| Workload | Current | Exact headroom | Short overlap | Exact headroom and short overlap |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: |\n")
	for _, r := range targets {
		fmt.Fprintf(&b, "| %s |", r.Workload)
		for _, p := range r.probes {
			fmt.Fprintf(&b, " %s%% / %s%% |", pct(p.hits, r.sequences), pct(p.literalBytes+p.matchBytes, r.Size))
		}
		b.WriteString("\n")
	}
	b.WriteString("\nCurrent requires 17 input bytes after the token and 46 destination bytes at the output cursor, at most 14 literals, and a non-overlapping match of at most 32 bytes. Exact headroom preserves both snapshot widths and requires the larger of 16 input bytes and the bytes through the offset and optional first extension. Its output bound is the literal count plus 32. Short overlap assumes a short-copy routine that generates repeated bytes from the initialized period and preserves the selected physical bounds. The variants model eligibility.\n\n")

	b.WriteString("| Workload | Short snapshot | Offset-1 fill | Period seed | 32-byte expansion lanes | Scalar tail |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: |\n")
	for _, r := range targets {
		c := r.copies
		fmt.Fprintf(&b, "| %s | %s%% | %s%% | %s%% | %s%% | %s%% |\n", r.Workload,
			pct(c.snapshot.bytes, r.matches.bytes), pct(c.fill.bytes, r.matches.bytes),
			pct(c.seed.bytes, r.matches.bytes), pct(c.vector.bytes, r.matches.bytes), pct(c.scalar.bytes, r.matches.bytes))
	}
	b.WriteString("\nCopy-stage percentages use logical match bytes. Sequence counts per copy stage in the CSV can overlap. Each short-probe hit performs one 16-byte literal store and one 32-byte match store. Physical store bytes for this path include any scratch bytes within the destination slice. The probe outcome CSV uses the first failed condition in guard order.\n")
	return b.String()
}

func describeDistances(r shape) string {
	top := topDistances(r, false, 3)
	if len(top) == 0 {
		return "N/A"
	}
	parts := make([]string, 0, len(top))
	for _, d := range top {
		parts = append(parts, fmt.Sprintf("%d (%d matches)", d.distance, d.sequences))
	}
	return strings.Join(parts, ", ")
}

func itoa(i int) string { return strconv.Itoa(i) }

func pct(num, denom int) string {
	if denom == 0 {
		return "N/A"
	}
	return fmt.Sprintf("%.3f", float64(num)*100/float64(denom))
}
