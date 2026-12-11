package launcher

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ulikunitz/xz"
)

// unpack reads an engine's archive, name, from r into dir, a directory that exists and is empty: a tar compressed with
// gzip (.tgz, .tar.gz) or with xz (.tar.xz). Every entry is made through an os.Root of dir and under a name that
// stays inside it, so nothing an archive names can reach outside; a symbolic link is made only when its own target
// stays inside the archive too, which os.Root leaves to the caller. An entry that is not a directory, a file or such
// a link is skipped: an engine runs without a device or a pipe.
func unpack(ctx context.Context, name string, r io.Reader, dir string) error {
	var stream io.Reader
	switch {
	case strings.HasSuffix(name, ".tar.xz"):
		decompressed, err := xz.NewReader(r)
		if err != nil {
			return fmt.Errorf("launcher: %s is not xz: %w", name, err)
		}
		stream = decompressed
	case strings.HasSuffix(name, ".tgz"), strings.HasSuffix(name, ".tar.gz"):
		decompressed, err := gzip.NewReader(r)
		if err != nil {
			return fmt.Errorf("launcher: %s is not gzip: %w", name, err)
		}
		defer decompressed.Close()
		stream = decompressed
	default:
		return fmt.Errorf("launcher: %s is not an archive the launcher reads", name)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	entries := tar.NewReader(stream)
	for {
		header, err := entries.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("launcher: %s does not read as a tar: %w", name, err)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := makeEntry(root, header, entries); err != nil {
			return fmt.Errorf("launcher: %s: %s: %w", name, header.Name, err)
		}
	}
}

// makeEntry makes one entry of an archive under root.
func makeEntry(root *os.Root, header *tar.Header, r io.Reader) error {
	name, err := inside(header.Name)
	if err != nil {
		return err
	}
	switch header.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(name, 0o755)
	case tar.TypeReg, tar.TypeSymlink:
		// An archive may list a file or a link before the directory it is in, or list no directory at all.
		if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if header.Typeflag == tar.TypeSymlink {
			if _, err := inside(path.Join(path.Dir(filepath.ToSlash(name)), header.Linkname)); err != nil || filepath.IsAbs(header.Linkname) {
				return fmt.Errorf("its link %q does not stay inside the archive", header.Linkname)
			}
			return root.Symlink(header.Linkname, name)
		}
		mode := header.FileInfo().Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.Copy(file, r)
		if closed := file.Close(); err == nil {
			err = closed
		}
		return err
	default:
		return nil
	}
}

// inside is name as a path under the archive's root: it is refused when it is absolute or would leave the root.
func inside(name string) (string, error) {
	name = filepath.ToSlash(name)
	if path.IsAbs(name) || strings.HasPrefix(name, "../") || path.Clean(name) == ".." {
		return "", fmt.Errorf("%q does not stay inside the archive", name)
	}
	return filepath.FromSlash(path.Clean(name)), nil
}
