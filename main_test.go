package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirFindsFlakyPatterns(t *testing.T) {
	dir := t.TempDir()
	content := "import time\ndef test_slow():\n    time.sleep(1)\n    x = datetime.now()\n"
	if err := os.WriteFile(filepath.Join(dir, "test_sample.py"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	hits, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) < 2 {
		t.Fatalf("expected >= 2 hits, got %+v", hits)
	}
}

func TestAllRuleCategoriesAndSkipDirs(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "__tests__"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules"), 0o700); err != nil {
		t.Fatal(err)
	}

	jsTest := stringsJoin(
		"// flaky helper",
		"const n = Math.random();",
		"const url = 'http://0.0.0.0:8080/health';",
		"setTimeout(fn, 10);",
		"const ts = Date.now();",
	)
	if err := os.WriteFile(filepath.Join(dir, "__tests__", "helper.js"), []byte(jsTest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", "ignored_test.js"), []byte("setTimeout(fn, 1);"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.py"), []byte("time.sleep(5)\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	hits, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]bool{}
	for _, h := range hits {
		codes[h.Code] = true
	}
	for _, want := range []string{"SLEEP", "WALL_CLOCK", "UNSEEDED_RAND", "HARDCODED_PORT", "FLAKY_MARKER"} {
		if !codes[want] {
			t.Fatalf("missing expected rule %s in %+v", want, hits)
		}
	}
	if len(hits) != 5 {
		t.Fatalf("expected exactly 5 hits (node_modules & non-test skipped), got %d: %+v", len(hits), hits)
	}
}

func stringsJoin(lines ...string) string {
	out := ""
	for i, l := range lines {
		if i > 0 {
			out += "\n"
		}
		out += l
	}
	return out
}
