// Package atomicfile replaces a file's contents via a sibling
// temporary file and a rename, so readers never see a partial write.
package atomicfile

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Write creates a temporary file next to path, lets fn fill it,
// syncs it and renames it over path. A symlink is followed, so its
// target is replaced and the link stays. The permission bits of an
// existing path are kept; a new path gets 0644. Setuid, setgid and
// sticky are dropped: the new file belongs to the caller, so keeping
// them would grant the caller's identity. Filesystems that refuse
// chmod (some SMB, FUSE and exFAT mounts) keep whatever mode the
// temporary file got. On any other error the temporary file is
// removed and path is left untouched.
//
// Because the file is replaced rather than rewritten, a hard link to
// it is split off and the owner becomes the calling user.
//
// fn must release any handle it holds on path before returning:
// Windows refuses to rename over a file that is still open.
func Write(path string, fn func(w io.Writer) error) (err error) {
	if resolved, evalErr := filepath.EvalSymlinks(path); evalErr == nil {
		path = resolved
	}
	mode := fs.FileMode(0o644)
	if st, statErr := os.Stat(path); statErr == nil {
		mode = st.Mode().Perm()
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return statErr
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".tunetag-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if err := fn(tmp); err != nil {
		return err
	}
	_ = tmp.Chmod(mode)
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
