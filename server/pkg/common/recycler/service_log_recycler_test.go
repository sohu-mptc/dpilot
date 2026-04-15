package recycler

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("content"), 0o644); err != nil {
		t.Fatalf("failed to write file %s: %v", p, err)
	}
}

func TestRecycleLogFiles_NoDir(t *testing.T) {
	// use a path that does not exist
	nonExist := filepath.Join(os.TempDir(), "dpilot-test-nonexist")
	// ensure removed
	_ = os.RemoveAll(nonExist)
	r := NewServiceLogRecycler(nonExist, "app.log", 2)
	// should not panic or create files
	r.RecycleLogFiles()
}

func TestRecycleLogFiles_NoDeleteWhenBelowMax(t *testing.T) {
	d := t.TempDir()
	writeFile(t, d, "app.log.1")
	writeFile(t, d, "app.log.2")

	r := NewServiceLogRecycler(d, "app.log", 5)
	r.RecycleLogFiles()

	// both files should still exist
	if _, err := os.Stat(filepath.Join(d, "app.log.1")); err != nil {
		t.Fatalf("expected app.log.1 to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(d, "app.log.2")); err != nil {
		t.Fatalf("expected app.log.2 to exist: %v", err)
	}
}

func TestRecycleLogFiles_DeleteExcessFiles(t *testing.T) {
	d := t.TempDir()
	// names chosen so reverse lexicographic order is predictable
	writeFile(t, d, "app.log.20230103")
	writeFile(t, d, "app.log.20230102")
	writeFile(t, d, "app.log.20230101")
	// add a directory (should be ignored)
	_ = os.Mkdir(filepath.Join(d, "subdir"), 0o755)

	r := NewServiceLogRecycler(d, "app.log", 2)
	r.RecycleLogFiles()

	// After recycling, the oldest (lexicographically smallest) should be removed
	if _, err := os.Stat(filepath.Join(d, "app.log.20230101")); !os.IsNotExist(err) {
		// either file exists (unexpected) or stat returned another error
		if err == nil {
			t.Fatalf("expected app.log.20230101 to be deleted")
		} else {
			t.Fatalf("unexpected error when statting app.log.20230101: %v", err)
		}
	}

	// the other two should remain
	if _, err := os.Stat(filepath.Join(d, "app.log.20230102")); err != nil {
		t.Fatalf("expected app.log.20230102 to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(d, "app.log.20230103")); err != nil {
		t.Fatalf("expected app.log.20230103 to exist: %v", err)
	}
}
