// Command pmu records Linux perf counts and sampled stacks separately from
// the latency experiment. The target runs under the caller's own permissions.
package main

import (
	"bytes"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const size = 1048576

var (
	cpu     = flag.Int("cpu", 21, "logical processor")
	dec     = flag.String("decoders", "blood,rattle,godec,cdec,gopure", "comma-separated executable names")
	bin     = flag.String("bin", "bin", "directory with release runners")
	blocks  = flag.String("blocks", ".work/blocks", "cmd/shape output")
	out     = flag.String("out", "", "new results folder")
	perf    = flag.String("perf", "perf", "perf or site launcher")
	samples = flag.Int("samples", 3, "independent counts per event set")
	record  = flag.Bool("record", true, "collect cycles samples with frame pointers")
	events  = []string{
		"cycles:u,instructions:u,branches:u,branch-misses:u",
		"cache-references:u,cache-misses:u,stalled-cycles-frontend:u,stalled-cycles-backend:u,ls_bad_status2.stli_other:u",
	}
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	flag.Parse()
	if *cpu < 0 || *samples < 1 || *out == "" {
		flag.Usage()
		os.Exit(1)
	}
	check(os.Mkdir(*out, 0755))
	f, err := os.Create(filepath.Join(*out, "counts.csv"))
	check(err)
	w := csv.NewWriter(f)
	check(w.Write([]string{"decoder", "workload", "repeat", "set", "cpu", "warmup", "iterations", "elapsed_ns", "sink", "event", "value", "runtime_ns", "running_pct"}))
	for _, kind := range []string{"repetitive", "silesia", "logs", "json"} {
		for _, name := range strings.Split(*dec, ",") {
			if name != "blood" && name != "cdec" && name != "godec" && name != "gopure" && name != "rattle" {
				log.Fatal("invalid executable")
			}
			key := name + "-" + kind
			args := []string{"taskset", "-c", strconv.Itoa(*cpu), filepath.Join(*bin, name), "bench", "normal", filepath.Join(*blocks, kind+"-1048576.lz4"), "1048576", "32"}
			// Calibrate from the internal timer. perf does count startup and warmup.
			ns, _ := invoke([]string{"stat", "-x", ";", "-e", "cycles:u"}, args, 128)
			iters := max(512, min(30000, int(128*300000000/ns)))
			var reference string
			for rep := 1; rep <= *samples; rep++ {
				for i, set := range events {
					var stderr bytes.Buffer
					elapsed, sink := invoke([]string{"stat", "--no-big-num", "-x", ";", "-e", set}, args, iters, &stderr)
					if reference != "" && sink != reference {
						log.Fatalf("%s inconsistent checksum", key)
					}
					reference = sink
					seen := 0
					for _, line := range strings.Split(stderr.String(), "\n") {
						p := strings.Split(line, ";")
						if len(p) < 5 || strings.TrimSpace(p[2]) == "" {
							continue
						}
						val := strings.TrimSpace(p[0])
						if strings.HasPrefix(val, "<") {
							val = "N/A"
						} else if _, e := strconv.ParseUint(val, 10, 64); e != nil {
							continue
						}
						check(w.Write([]string{name, kind, strconv.Itoa(rep), strconv.Itoa(i), strconv.Itoa(*cpu), "32", strconv.Itoa(iters), strconv.FormatInt(elapsed, 10), sink, strings.TrimSpace(p[2]), val, p[3], p[4]}))
						seen++
					}
					if seen != len(strings.Split(set, ",")) {
						log.Fatalf("unexpected stat output %s", stderr.String())
					}
					w.Flush()
					check(w.Error())
				}
			}
			if *record {
				path := filepath.Join(*out, key+".data")
				invoke([]string{"record", "--no-buildid", "--no-buildid-cache", "-F", "997", "-e", "cycles:u", "--call-graph", "fp", "-o", path}, args, iters*3)
			}
			fmt.Println(key, iters)
		}
	}
	check(f.Close())
}
func invoke(options, args []string, n int, stat ...*bytes.Buffer) (int64, string) {
	all := append(append(append(options, "--"), args...), strconv.Itoa(n))
	cmd := exec.Command(*perf, all...)
	var b bytes.Buffer
	errlog := &b
	if len(stat) > 0 {
		errlog = stat[0]
	}
	cmd.Stderr = errlog
	output, err := cmd.Output()
	if err != nil {
		log.Fatalf("perf %s %v %s", options[0], err, errlog.String())
	}
	p := strings.Fields(string(output))
	if len(p) < 3 || p[1] != strconv.Itoa(size) {
		log.Fatal("bad runner output")
	}
	elapsed, e := strconv.ParseInt(p[0], 10, 64)
	check(e)
	if elapsed <= 0 {
		log.Fatal("invalid duration")
	}
	return elapsed, p[2]
}
