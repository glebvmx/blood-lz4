package main

import (
	"encoding/xml"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
)

const (
	canvasWidth = 1200
	margin      = 16
	header      = 68
	frameHeight = 19
)

type node struct {
	name     string
	samples  uint64
	children map[string]*node
}

func (n *node) child(name string) *node {
	if n.children == nil {
		n.children = make(map[string]*node)
	}
	child := n.children[name]
	if child == nil {
		child = &node{name: name}
		n.children[name] = child
	}
	return child
}

func renderSVG(title string, folded []string, p profile) string {
	root := node{name: "All samples", samples: p.total}
	depth := 0
	for _, stack := range folded {
		frames := strings.Split(stack, ";")
		depth = max(depth, len(frames))
		current := &root
		for _, symbol := range frames {
			current = current.child(symbol)
			current.samples += p.stacks[stack]
		}
	}

	height := header + (depth+1)*frameHeight + margin
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title detail">
`, canvasWidth, height, canvasWidth, height)
	fmt.Fprintf(&svg, "  <title id=\"title\">%s</title>\n", xmlText(title))
	fmt.Fprintf(&svg, "  <desc id=\"detail\">%d recorded samples. Frame width is proportional to sample count. Callers are below their callees.</desc>\n", p.total)
	svg.WriteString(`  <style>
    .heading { font: 600 23px sans-serif; fill: #16202b; }
    .units { font: 13px sans-serif; fill: #374151; }
    .label { font: 11px monospace; fill: #18212d; pointer-events: none; }
  </style>
  <rect width="100%" height="100%" fill="#faf9f6"/>
`)
	fmt.Fprintf(&svg, "  <text x=\"%d\" y=\"32\" class=\"heading\">%s</text>\n", margin, xmlText(title))
	fmt.Fprintf(&svg, "  <text x=\"%d\" y=\"54\" class=\"units\">%d samples · width by sample count · callers below callees</text>\n", margin, p.total)
	scale := float64(canvasWidth-2*margin) / float64(p.total)
	drawNode(&svg, &root, 0, height-margin-frameHeight, scale, p.total)
	svg.WriteString("</svg>\n")
	return svg.String()
}

func drawNode(svg *strings.Builder, n *node, start uint64, y int, scale float64, total uint64) {
	x := margin + float64(start)*scale
	width := float64(n.samples) * scale
	color := frameColor(n.name)
	if n.samples == total && y >= 0 && start == 0 && n.name == "All samples" {
		color = "#bcd1e2"
	}
	fmt.Fprintf(svg, "  <g><title>%s · %d samples (%.2f%%)</title>\n", xmlText(n.name), n.samples, float64(n.samples)*100/float64(total))
	fmt.Fprintf(svg, "    <rect x=\"%.6f\" y=\"%d\" width=\"%.6f\" height=\"%d\" fill=\"%s\"/>\n", x, y, width, frameHeight-1, color)
	if label := frameLabel(n.name, width); label != "" {
		fmt.Fprintf(svg, "    <text x=\"%.6f\" y=\"%d\" class=\"label\">%s</text>\n", x+4, y+13, xmlText(label))
	}
	svg.WriteString("  </g>\n")

	names := make([]string, 0, len(n.children))
	for name := range n.children {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		child := n.children[name]
		drawNode(svg, child, start, y-frameHeight, scale, total)
		start += child.samples
	}
}

func frameColor(name string) string {
	if name == "[unknown]" {
		return "#dbdee3"
	}
	hash := fnv.New32a()
	hash.Write([]byte(name))
	hue := 10 + hash.Sum32()%37
	return fmt.Sprintf("hsl(%d, 72%%, 77%%)", hue)
}

func frameLabel(name string, width float64) string {
	chars := int((width - 8) / 7)
	if chars < 2 {
		return ""
	}
	runes := []rune(name)
	if len(runes) <= chars {
		return name
	}
	return string(runes[:chars-1]) + "…"
}

func xmlText(text string) string {
	var escaped strings.Builder
	xml.EscapeText(&escaped, []byte(text))
	return escaped.String()
}
