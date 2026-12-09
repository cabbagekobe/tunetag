package atomicfile

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeString(s string) func(io.Writer) error {
	return func(w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	}
}

func TestWrite_ReplacesContentAndKeepsMode(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("old"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := Write(p, writeString("new")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "new" {
		t.Errorf("content = %q, want new", got)
	}
	if runtime.GOOS == "windows" {
		return
	}
	st, _ := os.Stat(p)
	if m := st.Mode().Perm(); m != 0o640 {
		t.Errorf("mode = %o, want 640", m)
	}
}

func TestWrite_NewFileGets0644(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permission bits are not meaningful on Windows")
	}
	p := filepath.Join(t.TempDir(), "f")
	if err := Write(p, writeString("x")); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(p)
	if m := st.Mode().Perm(); m != 0o644 {
		t.Errorf("mode = %o, want 644", m)
	}
}

func TestWrite_ErrorLeavesOriginalAndNoTemp(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f")
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err := Write(p, func(w io.Writer) error {
		_, _ = io.WriteString(w, "partial")
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "old" {
		t.Errorf("original modified: %q", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temp file left behind: %d entries", len(entries))
	}
}

func TestWrite_ThroughSymlinkUpdatesTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need extra privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "lib", "song")
	if err := os.Mkdir(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := Write(link, writeString("new")); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Lstat(link); st.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("link replaced by a regular file (mode %v)", st.Mode())
	}
	if got, _ := os.ReadFile(target); string(got) != "new" {
		t.Errorf("target = %q, want new", got)
	}
}

func TestWrite_DropsSetgid(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no setgid on Windows")
	}
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, 0o750|fs.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(p); st.Mode()&fs.ModeSetgid == 0 {
		t.Skip("filesystem or group membership does not allow setgid here")
	}
	if err := Write(p, writeString("new")); err != nil {
		t.Fatal(err)
	}
	// The rewritten file belongs to the writer, so carrying setgid
	// (or setuid) over would grant the writer's group (or user).
	st, _ := os.Stat(p)
	if st.Mode()&fs.ModeSetgid != 0 || st.Mode().Perm() != 0o750 {
		t.Errorf("mode = %v, want 750 without setgid", st.Mode())
	}
}

func TestWrite_SymlinkLoopFailsAndKeepsLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need extra privileges on Windows")
	}
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := os.Symlink(b, a); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a, b); err != nil {
		t.Fatal(err)
	}
	if err := Write(a, writeString("new")); err == nil {
		t.Error("Write through a symlink loop succeeded, want error")
	}
	if st, _ := os.Lstat(a); st.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("link replaced by a regular file (mode %v)", st.Mode())
	}
}
