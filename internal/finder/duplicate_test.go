package finder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindGroupsDuplicatesByNameAndSize(t *testing.T) {
	root := t.TempDir()
	dirA := filepath.Join(root, "a")
	dirB := filepath.Join(root, "b")
	if err := os.MkdirAll(dirA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirB, 0o755); err != nil {
		t.Fatal(err)
	}

	fileA := filepath.Join(dirA, "photo.jpg")
	fileB := filepath.Join(dirB, "photo.jpg")
	diffSize := filepath.Join(root, "photo.jpg")
	unique := filepath.Join(dirA, "notes.txt")

	for path, content := range map[string]string{
		fileA:    "same-bytes",
		fileB:    "same-bytes",
		diffSize: "different-length-bytes",
		unique:   "same-bytes",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Find(root)
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}

	dupKey := FileData{Name: "photo.jpg", Size: int64(len("same-bytes"))}
	if len(got[dupKey]) != 2 {
		t.Fatalf("expected 2 duplicates for %+v, got %v", dupKey, got[dupKey])
	}
	if got[dupKey][0] != fileA || got[dupKey][1] != fileB {
		t.Fatalf("expected sorted paths [%s, %s], got %v", fileA, fileB, got[dupKey])
	}

	diffKey := FileData{Name: "photo.jpg", Size: int64(len("different-length-bytes"))}
	if len(got[diffKey]) != 1 {
		t.Fatalf("expected 1 file for different size key, got %v", got[diffKey])
	}
}

func TestFindSkipsSymlinks(t *testing.T) {
	root := t.TempDir()
	realFile := filepath.Join(root, "a", "data.txt")
	linkDir := filepath.Join(root, "b")
	if err := os.MkdirAll(filepath.Dir(realFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(realFile, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realFile, filepath.Join(linkDir, "data.txt")); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}

	got, err := Find(root)
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}

	key := FileData{Name: "data.txt", Size: 5}
	if len(got[key]) != 1 {
		t.Fatalf("expected symlink to be skipped and only 1 regular file, got %v", got[key])
	}
}

func TestFindReturnsErrorForMissingRoot(t *testing.T) {
	if _, err := Find(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected error for missing root directory")
	}
}
