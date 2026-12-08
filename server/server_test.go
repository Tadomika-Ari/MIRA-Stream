package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestServerStart(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "test-folder"),
		os.DirFS(filepath.Join("..", "test-folder"))); err != nil {
		t.Fatal(err)
	}

	if err := os.CopyFS(filepath.Join(root, "config"),
		os.DirFS(filepath.Join("..", "config"))); err != nil {
		t.Fatal(err)
	}
}
