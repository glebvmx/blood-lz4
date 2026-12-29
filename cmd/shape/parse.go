package main

import (
	"encoding/binary"
	"fmt"
)

type band struct {
	name string
	last int
}

var literalBands = []band{
	{"0", 0}, {"1-7", 7}, {"8-14", 14}, {"15-31", 31},
	{"32-255", 255}, {"256-1023", 1023}, {"1024+", 1 << 30},
}

var matchBands = []band{
	{"4", 4}, {"5-7", 7}, {"8-15", 15}, {"16-18", 18},
	{"19-31", 31}, {"32", 32}, {"33-63", 63}, {"64-255", 255},
	{"256-1023", 1023}, {"1024+", 1 << 30},
}

var offsetBands = []band{
	{"1", 1}, {"2", 2}, {"3-7", 7}, {"8-15", 15}, {"16-31", 31},
	{"32-63", 63}, {"64-255", 255}, {"256-1023", 1023},
	{"1024-4095", 4095}, {"4096-16383", 16383}, {"16384-65535", 65535},
}

type count struct {
	sequences int
	bytes     int
}

func (c *count) add(length int) {
	c.sequences++
	c.bytes += length
}

type probeModel int

const (
	current probeModel = iota
	exactHeadroom
	shortOverlap
	exactHeadroomAndShortOverlap
	probeModelCount
)

var probeNames = [probeModelCount]string{
	"current", "exact-headroom", "short-overlap", "exact-headroom-and-short-overlap",
}

type probeCount struct {
	attempts      int
	hits          int
	literalBytes  int
	matchBytes    int
	overlapHits   int
	distance1Hits int
}

type copyStats struct {
	snapshot    count
	fill        count
	seed        count
	vector      count
	vectorLanes int
	scalar      count
}

type shape struct {
	fixture
	sequences       int
	literals        int
	literalExtBytes int
	matchExtBytes   int
	matches         count
	short           count
	long            count
	overlap         count
	distance1       count
	largestMatch    int
	largestDistance int
	lastLiterals    int
	literalSizes    []count
	matchSizes      []count
	offsets         []count
	distances       map[int]count
	probes          [probeModelCount]probeCount
	currentOutcomes [len(outcomeNames)]count
	copies          copyStats
}

var outcomeNames = [...]string{
	"terminal", "literal-extension", "input-guard", "output-guard",
	"long-match", "overlap", "hit",
}

type sequence struct {
	inputAfterToken int
	outputRemaining int
	literal         int
	match           int
	distance        int
	hasMatchExt     bool
}

// analyze reads the block grammar and advances logical cursors. It never
// reconstructs output bytes or invokes a decompressor.
func analyze(f fixture, block []byte) (shape, error) {
	row := shape{
		fixture:      f,
		literalSizes: make([]count, len(literalBands)),
		matchSizes:   make([]count, len(matchBands)),
		offsets:      make([]count, len(offsetBands)),
		distances:    make(map[int]count),
	}
	pos, used, lastMatch := 0, 0, 0
	for pos < len(block) {
		at := pos
		token := block[pos]
		pos++
		seq := sequence{
			inputAfterToken: len(block) - pos,
			outputRemaining: f.Size - used,
			hasMatchExt:     token&15 == 15,
		}
		ext := pos
		var err error
		seq.literal, err = readLength(block, &pos, int(token>>4), token>>4 == 15, f.Size-used)
		if err != nil {
			return shape{}, fmt.Errorf("token at %d, literal length: %w", at, err)
		}
		row.literalExtBytes += pos - ext
		if seq.literal > len(block)-pos {
			return shape{}, fmt.Errorf("token at %d: truncated literals", at)
		}
		pos += seq.literal
		used += seq.literal
		if pos == len(block) {
			row.observe(seq)
			row.lastLiterals = seq.literal
			if used != f.Size {
				return shape{}, fmt.Errorf("parsed %d output bytes, expected %d", used, f.Size)
			}
			if lastMatch != 0 && (seq.literal < 5 || lastMatch+seq.literal < 12) {
				return shape{}, fmt.Errorf("strict ending failed: last match %d, final literals %d", lastMatch, seq.literal)
			}
			if err := row.checkTotals(); err != nil {
				return shape{}, err
			}
			return row, nil
		}
		if len(block)-pos < 2 {
			return shape{}, fmt.Errorf("token at %d: truncated distance", at)
		}
		seq.distance = int(binary.LittleEndian.Uint16(block[pos:]))
		pos += 2
		if seq.distance == 0 || seq.distance > used {
			return shape{}, fmt.Errorf("token at %d: distance %d outside dictionary of %d bytes", at, seq.distance, used)
		}
		ext = pos
		seq.match, err = readLength(block, &pos, int(token&15)+4, seq.hasMatchExt, f.Size-used)
		if err != nil {
			return shape{}, fmt.Errorf("token at %d, match length: %w", at, err)
		}
		row.matchExtBytes += pos - ext
		row.observe(seq)
		used += seq.match
		lastMatch = seq.match
	}
	return shape{}, fmt.Errorf("block has no terminal literal sequence")
}

func (row shape) checkTotals() error {
	payload := row.literals + row.matches.bytes
	packed := row.sequences + row.literals + 2*row.matches.sequences + row.literalExtBytes + row.matchExtBytes
	if payload != row.Size || packed != row.Packed {
		return fmt.Errorf("shape totals: output %d (expected %d), packed %d (expected %d)", payload, row.Size, packed, row.Packed)
	}
	c := row.copies
	copyBytes := c.snapshot.bytes + c.fill.bytes + c.seed.bytes + c.vector.bytes + c.scalar.bytes
	if copyBytes != row.matches.bytes || c.snapshot.sequences != row.probes[current].hits {
		return fmt.Errorf("copy model totals: match bytes %d (expected %d), snapshots %d (expected %d)",
			copyBytes, row.matches.bytes, c.snapshot.sequences, row.probes[current].hits)
	}
	return nil
}

func readLength(block []byte, pos *int, base int, extended bool, limit int) (int, error) {
	if base > limit {
		return 0, fmt.Errorf("length exceeds remaining output")
	}
	if !extended {
		return base, nil
	}
	length := base
	for *pos < len(block) {
		part := int(block[*pos])
		*pos += 1
		if part > limit-length {
			return 0, fmt.Errorf("extension exceeds remaining output")
		}
		length += part
		if part != 255 {
			return length, nil
		}
	}
	return 0, fmt.Errorf("missing extension terminator")
}

func addBand(bands []band, stats []count, value, length int) {
	for i, bucket := range bands {
		if value <= bucket.last {
			stats[i].add(length)
			return
		}
	}
}

func (row *shape) observe(s sequence) {
	row.sequences++
	row.literals += s.literal
	addBand(literalBands, row.literalSizes, s.literal, s.literal)
	row.currentOutcomes[s.currentOutcome()].add(s.literal + s.match)
	if s.match == 0 {
		return
	}
	row.matches.add(s.match)
	row.largestMatch = max(row.largestMatch, s.match)
	row.largestDistance = max(row.largestDistance, s.distance)
	addBand(matchBands, row.matchSizes, s.match, s.match)
	addBand(offsetBands, row.offsets, s.distance, s.match)
	distance := row.distances[s.distance]
	distance.add(s.match)
	row.distances[s.distance] = distance
	if s.match <= 32 {
		row.short.add(s.match)
	} else {
		row.long.add(s.match)
	}
	if s.match > s.distance {
		row.overlap.add(s.match)
	}
	if s.distance == 1 {
		row.distance1.add(s.match)
	}

	for variant := current; variant < probeModelCount; variant++ {
		row.probes[variant].observe(variant, s)
	}
	if s.currentOutcome() == len(outcomeNames)-1 {
		row.copies.snapshot.add(s.match)
		return
	}
	row.copies.expand(s.distance, s.match)
}

func (s sequence) currentOutcome() int {
	switch {
	case s.match == 0:
		return 0
	case s.literal >= 15:
		return 1
	case s.inputAfterToken < 17:
		return 2
	case s.outputRemaining < 46:
		return 3
	case s.match > 32:
		return 4
	case s.distance < s.match:
		return 5
	default:
		return 6
	}
}

func (p *probeCount) observe(model probeModel, s sequence) {
	if s.literal >= 15 {
		return
	}
	inputNeed, outputNeed := 17, 46
	if model == exactHeadroom || model == exactHeadroomAndShortOverlap {
		offsetEnd := s.literal + 2
		if s.hasMatchExt {
			offsetEnd++
		}
		inputNeed = max(16, offsetEnd)
		outputNeed = s.literal + 32
	}
	if s.inputAfterToken < inputNeed || s.outputRemaining < outputNeed {
		return
	}
	p.attempts++
	if s.match > 32 {
		return
	}
	if s.distance < s.match {
		if model == current || model == exactHeadroom {
			return
		}
		p.overlapHits++
	}
	if s.distance == 1 {
		p.distance1Hits++
	}
	p.hits++
	p.literalBytes += s.literal
	p.matchBytes += s.match
}

// expand mirrors the current Blood fallback's logical writes. The separate
// short path uses one 16-byte literal and one 32-byte match snapshot.
func (c *copyStats) expand(distance, length int) {
	if distance == 1 {
		c.fill.add(length)
		return
	}
	remaining := length
	if length >= 32 {
		for distance < 32 && remaining >= distance {
			c.seed.bytes += distance
			remaining -= distance
			distance += distance
		}
		if remaining < length {
			c.seed.sequences++
		}
		if lanes := remaining / 32; lanes != 0 {
			c.vector.add(lanes * 32)
			c.vectorLanes += lanes
			remaining -= lanes * 32
		}
	}
	if remaining > 0 {
		c.scalar.add(remaining)
	}
}
