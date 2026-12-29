package main

import (
	"bufio"
	"errors"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type profile struct {
	stacks map[string]uint64
	total  uint64
}

type frame struct {
	address string
	symbol  string
	dso     string
}

type sample struct {
	header  frame
	hasHead bool
	callers []frame
}

var ipToken = regexp.MustCompile(`^(?:0[xX])?[[:xdigit:]]{1,16}$`)
var offsetSuffix = regexp.MustCompile(`\+(?:0[xX])?[[:xdigit:]]+(?:/(?:0[xX])?[[:xdigit:]]+)?$`)

func readPerf(input io.Reader, binary string) (profile, error) {
	report := profile{stacks: make(map[string]uint64)}
	var current sample
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 16<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			report.add(current, binary)
			current = sample{}
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		f, fromHeader, ok := parseFrame(line)
		if !ok {
			continue
		}
		if fromHeader {
			current.header = f
			current.hasHead = true
		} else {
			current.callers = append(current.callers, f)
		}
	}
	if err := scanner.Err(); err != nil {
		return profile{}, err
	}
	report.add(current, binary)
	if report.total == 0 {
		if binary != "" {
			return profile{}, errors.New("no samples matched the requested DSO basename")
		}
		return profile{}, errors.New("no samples found in perf script input")
	}
	return report, nil
}

func (p *profile) add(s sample, binary string) {
	include := binary == "" || (s.hasHead && s.header.dso == binary)
	for _, f := range s.callers {
		if f.dso == binary {
			include = true
			break
		}
	}
	if !include || (!s.hasHead && len(s.callers) == 0) {
		return
	}
	symbols := make([]string, 0, len(s.callers)+1)
	// perf lists the sampled function first. Folded and flame graph stacks
	// put callers on the left, so collect the explicit entries backwards.
	for i := len(s.callers) - 1; i >= 0; i-- {
		symbols = append(symbols, s.callers[i].symbol)
	}
	if s.hasHead && (len(s.callers) == 0 || s.header.address != s.callers[0].address) {
		symbols = append(symbols, s.header.symbol)
	}
	p.stacks[strings.Join(symbols, ";")]++
	p.total++
}

func parseFrame(line string) (frame, bool, bool) {
	prefix, dso, ok := splitDSO(line)
	if !ok {
		return frame{}, false, false
	}
	fields := strings.Fields(prefix)
	index := -1
	for i, field := range fields {
		if looksLikeIP(field) {
			index = i
			break
		}
	}
	// A comm such as "cdec" is itself a possible short hexadecimal
	// string. A following address marks the preceding field as comm.
	if index == 0 && len(fields) > 1 && looksLikeIP(fields[1]) {
		index++
	}
	if index < 0 {
		if prefix == "[unknown]" {
			return frame{symbol: "[unknown]"}, false, true
		}
		return frame{}, false, false
	}
	address := strings.ToLower(fields[index])
	address = strings.TrimLeft(strings.TrimPrefix(address, "0x"), "0")
	return frame{
		address: address,
		symbol:  normalizeSymbol(strings.Join(fields[index+1:], " ")),
		dso:     filepath.Base(strings.TrimSpace(strings.TrimSuffix(dso, " (deleted)"))),
	}, index > 0, true
}

func looksLikeIP(s string) bool {
	if !ipToken.MatchString(s) {
		return false
	}
	return s == "0" || len(s) >= 4 || strings.HasPrefix(strings.ToLower(s), "0x")
}

// The DSO is the final parenthesized field. Walk backward through balanced
// parentheses so paths and the "(deleted)" marker can contain parentheses.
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
			if depth != 0 {
				continue
			}
			if i == 0 || (line[i-1] != ' ' && line[i-1] != '\t') {
				return "", "", false
			}
			return strings.TrimSpace(line[:i]), line[i+1 : len(line)-1], true
		}
	}
	return "", "", false
}

func normalizeSymbol(symbol string) string {
	symbol = offsetSuffix.ReplaceAllString(strings.TrimSpace(symbol), "")
	// Keep the final package or function component. Neither raw DSO paths
	// nor path prefixes embedded by language toolchains reach the reports.
	for _, field := range strings.Fields(symbol) {
		if filepath.IsAbs(field) || strings.HasPrefix(field, "~/") ||
			(len(field) >= 3 && field[1] == ':' && (field[2] == '\\' || field[2] == '/')) {
			return "[unknown]"
		}
	}
	if slash := strings.LastIndexAny(symbol, "/\\"); slash >= 0 {
		symbol = symbol[slash+1:]
	}
	switch strings.ToLower(strings.TrimSpace(symbol)) {
	case "", "?", "??", "-", "(nil)", "[unknown]", "(unknown)", "<unknown>", "unknown", "[unresolved]":
		return "[unknown]"
	}
	if ipToken.MatchString(symbol) {
		return "[unknown]"
	}
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r):
			return ' '
		case r == ';':
			return ':'
		default:
			return r
		}
	}, symbol)
}
