package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestScanAndCompare(t *testing.T) {
	root := t.TempDir()
	out := t.TempDir()
	oldFile := filepath.Join(out, "old.json")
	newFile := filepath.Join(out, "new.json")
	htmlFile := filepath.Join(out, "report.html")
	if err := run([]string{"scan", "--path", root, "--json", oldFile}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "SECURITY.md"), []byte("Report issues securely."), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scan", "--path", root, "--json", newFile, "--html", htmlFile}, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run([]string{"compare", "--before", oldFile, "--after", newFile}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "SECURITY_POLICY: MISSING -> VERIFIED") {
		t.Fatal(b.String())
	}
	data, err := os.ReadFile(htmlFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "OpenCMMC") {
		t.Fatal("html missing brand")
	}
}
func TestFailOnObservedGap(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".github", "workflows", "test.yml")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("- uses: actions/checkout@v4\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scan", "--path", root, "--fail-on-gap"}, new(bytes.Buffer)); err == nil {
		t.Fatal("expected gap failure")
	}
}

func TestWriteSafeUsesPrivateReplacement(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "report.json")
	original := filepath.Join(dir, "original.json")
	if err := os.WriteFile(original, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(original, dst); err != nil {
		t.Fatal(err)
	}
	if err := writeSafe(dst, []byte("replacement")); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(original); err != nil || string(data) != "original" {
		t.Fatalf("hardlinked original changed: %q, %v", data, err)
	}
	if data, err := os.ReadFile(dst); err != nil || string(data) != "replacement" {
		t.Fatalf("missing replacement: %q, %v", data, err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(dst)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("report mode = %o", info.Mode().Perm())
		}
	}
}
