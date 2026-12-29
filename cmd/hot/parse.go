package main

import (
	"bufio"
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type symbolShare struct {
	symbol string
	pct    float64
}

type reportResult struct {
	samples string
	lost    string
	leaves  []symbolShare
}

var reportSamples = regexp.MustCompile(`^#\s*Samples:\s*([[:digit:],.]+[kKmMgG]?)\b`)
var reportLost = regexp.MustCompile(`(?i)^#\s*(?:total\s+)?lost\s+(?:samples|events):\s*([[:digit:],.]+[kKmMgG]?)\b`)
var userSymbol = regexp.MustCompile(`\s+\[\.\]\s+`)
var symbolOffset = regexp.MustCompile(`^(.*?)\s*\+\s*0[xX]([[:xdigit:]]+)(?:/0[xX][[:xdigit:]]+)?$`)
var ipPattern = regexp.MustCompile(`^(?:0[xX])?[[:xdigit:]]{4,16}$`)

func parseReport(data []byte, decoder string) reportResult {
	report := reportResult{samples: "N/A", lost: "N/A"}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			if match := reportSamples.FindStringSubmatch(line); match != nil {
				report.samples = strings.ReplaceAll(match[1], ",", "")
			}
			if match := reportLost.FindStringSubmatch(line); match != nil {
				report.lost = strings.ReplaceAll(match[1], ",", "")
			}
			continue
		}
		marker := userSymbol.FindStringIndex(line)
		if marker == nil {
			continue
		}
		left, symbol := strings.TrimSpace(line[:marker[0]]), line[marker[1]:]
		fields := strings.Fields(strings.TrimSuffix(left, " (deleted)"))
		if len(fields) < 2 || filepath.Base(fields[len(fields)-1]) != decoder ||
			!strings.HasSuffix(fields[0], "%") {
			continue
		}
		pct, err := strconv.ParseFloat(strings.TrimSuffix(fields[0], "%"), 64)
		if err != nil {
			continue
		}
		if match := symbolOffset.FindStringSubmatch(symbol); match != nil {
			symbol = match[1]
		}
		symbol = cleanSymbol(symbol)
		if symbol != "" {
			report.leaves = append(report.leaves, symbolShare{symbol, pct})
		}
	}
	return report
}

type offsetID struct {
	symbol string
	offset uint64
}

type offsetCount struct {
	offsetID
	count uint64
}

type leaf struct {
	dso    string
	offset offsetID
}

// parseOffsets counts all input samples for the denominator. It accepts only
// the first frame of each sample for attribution, even when a later frame
// belongs to the requested executable.
func parseOffsets(data []byte, decoder string) (uint64, uint64, []offsetCount, error) {
	var samples, runnerLeaves uint64
	hits := make(map[offsetID]uint64)
	var current leaf
	present, hasFrame := false, false
	flush := func() {
		if present {
			samples++
			if hasFrame && current.dso == decoder {
				runnerLeaves++
				if current.offset.symbol != "" {
					hits[current.offset]++
				}
			}
		}
		present, hasFrame = false, false
		current = leaf{}
	}
	scan := bufio.NewScanner(bytes.NewReader(data))
	scan.Buffer(make([]byte, 16<<10), 1<<20)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		present = true
		if !hasFrame {
			current, hasFrame = parseLeaf(line)
		}
	}
	if err := scan.Err(); err != nil {
		return 0, 0, nil, err
	}
	flush()
	if samples == 0 {
		return 0, 0, nil, fmt.Errorf("perf script returned no samples")
	}
	offsets := make([]offsetCount, 0, len(hits))
	for id, count := range hits {
		offsets = append(offsets, offsetCount{id, count})
	}
	sort.Slice(offsets, func(i, j int) bool {
		a, b := offsets[i], offsets[j]
		if a.count != b.count {
			return a.count > b.count
		}
		if a.symbol != b.symbol {
			return a.symbol < b.symbol
		}
		return a.offset < b.offset
	})
	return samples, runnerLeaves, offsets[:min(15, len(offsets))], nil
}

func parseLeaf(line string) (leaf, bool) {
	prefix, dso, ok := splitDSO(line)
	if !ok {
		return leaf{}, false
	}
	result := leaf{dso: filepath.Base(strings.TrimSpace(strings.TrimSuffix(dso, " (deleted)")))}
	fields := strings.Fields(prefix)
	for i, field := range fields {
		if !isIP(field) {
			continue
		}
		if i+1 < len(fields) && isIP(fields[i+1]) {
			// A hexadecimal-looking executable name may precede the IP.
			i++
		}
		symbol := strings.Join(fields[i+1:], " ")
		if match := symbolOffset.FindStringSubmatch(symbol); match != nil {
			offset, err := strconv.ParseUint(match[2], 16, 64)
			if err == nil {
				result.offset = offsetID{cleanSymbol(match[1]), offset}
			}
		}
		return result, true
	}
	// An unresolved innermost frame still prevents attribution to a caller.
	if strings.Contains(prefix, "[unknown]") {
		return result, true
	}
	return leaf{}, false
}

func isIP(field string) bool { return field == "0" || ipPattern.MatchString(field) }

func splitDSO(line string) (string, string, bool) {
	if !strings.HasSuffix(line, ")") {
		return "", "", false
	}
	depth := 0
	for i := len(line) - 1; i >= 0; i-- {
		switch line[i] {
		case ')':
			depth++
		case '(':
			depth--
			if depth == 0 && i > 0 && (line[i-1] == ' ' || line[i-1] == '\t') {
				return strings.TrimSpace(line[:i]), line[i+1 : len(line)-1], true
			}
		}
	}
	return "", "", false
}

func cleanSymbol(symbol string) string {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" || symbol == "??" ||
		strings.Contains(strings.ToLower(symbol), "unknown") ||
		(isIP(symbol) && strings.ContainsAny(symbol, "0123456789")) {
		return ""
	}
	for _, field := range strings.Fields(symbol) {
		field = strings.TrimLeft(field, "\"'([{")
		if filepath.IsAbs(field) || strings.HasPrefix(field, "~/") ||
			(len(field) >= 3 && field[1] == ':' && (field[2] == '\\' || field[2] == '/')) {
			return ""
		}
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, symbol)
}
