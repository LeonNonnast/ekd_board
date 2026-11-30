package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestKPICommandValidation(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	for _, args := range [][]string{nil, {"unknown"}, {"list", "extra"}, {"activate", "E01"}, {"activate", "E01@0"}, {"activate", "bad@1"}, {"rollback"}, {"import"}, {"list"}} {
		if err := runKPI(args, io.Discard); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
func TestDefinitionDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := readDefinitions(dir); err == nil {
		t.Fatal("accepted empty directory")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte("version: 1"), 0600); err != nil {
		t.Fatal(err)
	}
	b, err := readDefinitions(dir)
	if err != nil || len(b) != 1 {
		t.Fatalf("%d %v", len(b), err)
	}
	if err = os.Symlink(filepath.Join(dir, "a.yaml"), filepath.Join(dir, "b.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err = readDefinitions(dir); err == nil {
		t.Fatal("accepted symlink")
	}
}
