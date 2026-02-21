package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestZipDirectory(t *testing.T) {
	srcDir := t.TempDir()
	// Create some test files
	os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("hello"), 0644)
	os.MkdirAll(filepath.Join(srcDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(srcDir, "subdir", "file2.txt"), []byte("world"), 0644)

	destZip := filepath.Join(t.TempDir(), "test.zip")
	err := zipDirectory(srcDir, destZip)
	if err != nil {
		t.Fatalf("zipDirectory failed: %v", err)
	}

	// Verify zip exists and contains expected files
	r, err := zip.OpenReader(destZip)
	if err != nil {
		t.Fatalf("failed to open zip: %v", err)
	}
	defer r.Close()

	names := make(map[string]bool)
	for _, f := range r.File {
		names[f.Name] = true
	}
	if !names["file1.txt"] {
		t.Error("missing file1.txt in zip")
	}
	if !names["subdir/file2.txt"] {
		t.Error("missing subdir/file2.txt in zip")
	}
}

func TestUnzipToDirectory(t *testing.T) {
	// Create a zip first
	srcDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "data.txt"), []byte("content"), 0644)
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	if err := zipDirectory(srcDir, zipPath); err != nil {
		t.Fatalf("setup zip failed: %v", err)
	}

	// Unzip it
	destDir := filepath.Join(t.TempDir(), "out")
	err := unzipToDirectory(zipPath, destDir)
	if err != nil {
		t.Fatalf("unzipToDirectory failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(destDir, "data.txt"))
	if err != nil {
		t.Fatalf("failed to read extracted file: %v", err)
	}
	if string(data) != "content" {
		t.Errorf("got %q, want 'content'", data)
	}
}

func TestZipDirectory_AtomicWrite(t *testing.T) {
	srcDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "f.txt"), []byte("ok"), 0644)

	destZip := filepath.Join(t.TempDir(), "atomic.zip")
	err := zipDirectory(srcDir, destZip)
	if err != nil {
		t.Fatalf("zipDirectory failed: %v", err)
	}

	// The final file should exist (not .tmp)
	if _, err := os.Stat(destZip); os.IsNotExist(err) {
		t.Error("final zip file does not exist")
	}
	// The .tmp file should not exist
	if _, err := os.Stat(destZip + ".tmp"); !os.IsNotExist(err) {
		t.Error(".tmp file should not remain")
	}
}
