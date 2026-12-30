package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Rule struct {
	Code    string
	Pattern *regexp.Regexp
	Message string
}

var rules = []Rule{
	{"SLEEP", regexp.MustCompile(`\b(?:time\.sleep|time\.Sleep|Thread\.Sleep|Start-Sleep|setTimeout)\s*\(`), "wall-clock sleep makes tests slow and flaky"},
	{"WALL_CLOCK", regexp.MustCompile(`\b(?:time\.Now|DateTime\.Now|DateTime\.UtcNow|datetime\.now|Date\.now)\s*\(`), "direct wall-clock read without clock injection"},
	{"UNSEEDED_RAND", regexp.MustCompile(`\b(?:Math\.random|random\.(?:random|randint|choice)|rand\.(?:Intn|Int|Float64)|Random\.Shared|new Random)\b`), "unseeded randomness may cause intermittent failures"},
	{"HARDCODED_PORT", regexp.MustCompile(`(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\]):[1-9]\d{1,4}\b`), "hardcoded local port can collide in parallel CI"},
	{"FLAKY_MARKER", regexp.MustCompile(`(?i)\b(?:flaky|intermittent|retry\s*=\s*\d+)\b`), "explicit flaky/retry marker in test"},
}

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"bin":          true,
	"obj":          true,
	"__pycache__":  true,
	".venv":        true,
	"venv":         true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".next":        true,
	"vendor":       true,
}

type Hit struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Code string `json:"code"`
	Msg  string `json:"message"`
}

func isTestFile(path string) bool {
	norm := strings.ToLower(filepath.ToSlash(path))
	base := filepath.Base(norm)
	if strings.Contains(base, "test") || strings.Contains(base, ".spec.") {
		return true
	}
	for _, seg := range strings.Split(filepath.ToSlash(filepath.Dir(norm)), "/") {
		if seg == "__tests__" || seg == "tests" || seg == "test" {
			return true
		}
	}
	return false
}

func scanFile(root, path string) ([]Hit, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 2*1024*1024)

	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = path
	}
	rel = filepath.ToSlash(rel)

	var hits []Hit
	ln := 0
	for sc.Scan() {
		ln++
		text := sc.Text()
		for _, r := range rules {
			if r.Pattern.MatchString(text) {
				hits = append(hits, Hit{File: rel, Line: ln, Code: r.Code, Msg: r.Message})
			}
		}
	}
	if err := sc.Err(); err != nil {
		return hits, err
	}
	return hits, nil
}

func scanDir(root string) ([]Hit, error) {
	var hits []Hit
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !isTestFile(p) {
			return nil
		}
		fileHits, scanErr := scanFile(root, p)
		if scanErr != nil {
			return scanErr
		}
		hits = append(hits, fileHits...)
		return nil
	})
	return hits, err
}

func main() {
	dir := flag.String("dir", ".", "directory to scan for test files")
	asJSON := flag.Bool("json", false, "output hits as JSON")
	flag.Parse()

	hits, err := scanDir(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flakegrep: %v\n", err)
		os.Exit(2)
	}
	if *asJSON {
		if hits == nil {
			hits = []Hit{}
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(hits)
		if len(hits) > 0 {
			os.Exit(1)
		}
		return
	}
	if len(hits) == 0 {
		fmt.Println("flakegrep: OK — no flaky-test anti-patterns detected.")
		return
	}
	for _, h := range hits {
		fmt.Printf("[WARN] %s:%d (%s): %s\n", h.File, h.Line, h.Code, h.Msg)
	}
	fmt.Printf("flakegrep: %d potential flakiness signal(s)\n", len(hits))
	os.Exit(1)
}
