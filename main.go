package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Label struct {
	R1   bool   `json:"R1"`
	R2   bool   `json:"R2"`
	Note string `json:"note"`
}

type ContractResult struct {
	File       string    `json:"file"`
	Expected   Label     `json:"expected"`
	Findings   []Finding `json:"findings"`
	FlaggedR1  bool      `json:"flagged_r1"`
	FlaggedR2  bool      `json:"flagged_r2"`
	DurationUs int64     `json:"duration_us"`
}

type Confusion struct{ TP, FP, FN, TN int }

func (c *Confusion) add(expected, got bool) {
	switch {
	case expected && got:
		c.TP++
	case !expected && got:
		c.FP++
	case expected && !got:
		c.FN++
	default:
		c.TN++
	}
}

func main() {
	dir := flag.String("dir", "testdata", "folder of .sol files")
	labelsPath := flag.String("labels", "testdata/labels.json", "ground-truth labels")
	outPath := flag.String("out", "results.json", "where to write results")
	flag.Parse()

	raw, err := os.ReadFile(*labelsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read labels:", err)
		os.Exit(1)
	}
	labels := map[string]Label{}
	if err := json.Unmarshal(raw, &labels); err != nil {
		fmt.Fprintln(os.Stderr, "parse labels:", err)
		os.Exit(1)
	}
	files, _ := filepath.Glob(filepath.Join(*dir, "*.sol"))
	sort.Strings(files)

	detectors := []Detector{HiddenMintDetector{}, MutableFeeDetector{}}
	var results []ContractResult
	var r1, r2 Confusion
	var total time.Duration
	explained, findingsN := 0, 0
	for _, path := range files {
		src, _ := os.ReadFile(path)
		name := filepath.Base(path)
		start := time.Now()
		pc := Parse(name, string(src))
		var fs []Finding
		for _, d := range detectors {
			fs = append(fs, d.Detect(pc)...)
		}
		el := time.Since(start)
		total += el
		cr := ContractResult{File: name, Expected: labels[name], Findings: fs, DurationUs: el.Microseconds()}
		for _, f := range fs {
			findingsN++
			if f.Function != "" && f.Criterion != "" {
				explained++
			}
			if f.RuleID == "R1" {
				cr.FlaggedR1 = true
			}
			if f.RuleID == "R2" {
				cr.FlaggedR2 = true
			}
		}
		r1.add(cr.Expected.R1, cr.FlaggedR1)
		r2.add(cr.Expected.R2, cr.FlaggedR2)
		results = append(results, cr)
	}

	out := map[string]any{
		"contracts":        len(results),
		"r1":               r1,
		"r2":               r2,
		"findings":         findingsN,
		"explained":        explained,
		"mean_duration_us": float64(total.Microseconds()) / float64(len(results)),
		"results":          results,
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	_ = os.WriteFile(*outPath, b, 0o644)

	for _, cr := range results {
		mark := func(exp, got bool) string {
			switch {
			case exp && got:
				return "TP"
			case !exp && got:
				return "FP"
			case exp && !got:
				return "FN"
			}
			return "TN"
		}
		fmt.Printf("%-34s R1=%s R2=%s %4dus\n", cr.File, mark(cr.Expected.R1, cr.FlaggedR1), mark(cr.Expected.R2, cr.FlaggedR2), cr.DurationUs)
		for _, f := range cr.Findings {
			fmt.Printf("    %s %s(): %s\n", f.RuleID, f.Function, f.Evidence)
		}
	}
	fmt.Printf("\nR1 %+v\nR2 %+v\nfindings %d, explained %d, mean %.0fus\n", r1, r2, findingsN, explained, float64(total.Microseconds())/float64(len(results)))
}
