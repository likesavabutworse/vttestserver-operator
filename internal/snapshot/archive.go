package snapshot

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/klauspost/compress/zstd"
)

const (
	// MarkerFile is written last by a restore. Its presence means the restore finished.
	MarkerFile   = ".vttest-restored"
	lostAndFound = "lost+found"
)

// Digest is the sha256 and size of the compressed archive stream.
type Digest struct {
	SHA256    string
	SizeBytes int64
}

type counter struct{ n int64 }

func (c *counter) Write(p []byte) (int, error) { c.n += int64(len(p)); return len(p), nil }

// WriteArchive writes dir as a zstd compressed tar stream to w. It skips the
// restore marker, a root lost+found, sockets, and other special files that tar
// cannot hold. The digest covers the bytes written to w.
func WriteArchive(w io.Writer, dir string) (Digest, error) {
	h := sha256.New()
	c := &counter{}
	zw, err := zstd.NewWriter(io.MultiWriter(w, h, c))
	if err != nil {
		return Digest{}, err
	}
	tw := tar.NewWriter(zw)

	walkErr := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if rel == MarkerFile || rel == lostAndFound {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		mode := info.Mode()
		var link string
		switch {
		case mode.IsRegular(), mode.IsDir():
		case mode&fs.ModeSymlink != 0:
			if link, err = os.Readlink(p); err != nil {
				return err
			}
		default:
			// sockets, pipes and devices: not archived
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if mode.IsDir() {
			hdr.Name += "/"
		}
		hdr.Uname, hdr.Gname = "", ""
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if !mode.IsRegular() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		_, err = io.Copy(tw, f)
		return err
	})
	if walkErr != nil {
		return Digest{}, fmt.Errorf("archive %s: %w", dir, walkErr)
	}
	if err := tw.Close(); err != nil {
		return Digest{}, err
	}
	if err := zw.Close(); err != nil {
		return Digest{}, err
	}
	return Digest{SHA256: hex.EncodeToString(h.Sum(nil)), SizeBytes: c.n}, nil
}

// ExtractArchive reads a stream written by WriteArchive into dir. It rejects
// absolute paths, ".." segments and symlinks that point out of dir, because the
// stream comes from a remote store. It sets owners only when it runs as root.
// It reads the stream to its end, so the digest covers all bytes.
func ExtractArchive(r io.Reader, dir string) (Digest, error) {
	h := sha256.New()
	c := &counter{}
	tee := io.TeeReader(r, io.MultiWriter(h, c))
	zr, err := zstd.NewReader(tee)
	if err != nil {
		return Digest{}, err
	}
	defer zr.Close()
	tr := tar.NewReader(zr)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Digest{}, err
	}
	// Every write goes through root, which refuses any path that resolves outside dir, also
	// through symlinks that the archive created earlier.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Digest{}, err
	}
	defer func() { _ = root.Close() }()
	asRoot := os.Geteuid() == 0

	type dirMode struct {
		name string
		mode fs.FileMode
	}
	var dirs []dirMode

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Digest{}, fmt.Errorf("read archive: %w", err)
		}
		name := path.Clean(strings.TrimSuffix(hdr.Name, "/"))
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return Digest{}, fmt.Errorf("archive entry %q is outside the data dir", hdr.Name)
		}
		if err := extractEntry(root, hdr, name, tr); err != nil {
			return Digest{}, fmt.Errorf("archive entry %q: %w", hdr.Name, err)
		}
		if hdr.Typeflag == tar.TypeDir {
			dirs = append(dirs, dirMode{name, fs.FileMode(hdr.Mode).Perm()})
		}
		if asRoot {
			if err := root.Lchown(name, hdr.Uid, hdr.Gid); err != nil {
				return Digest{}, err
			}
		}
	}
	// Read the zstd stream to its end, so the decoder checks the frame checksum:
	// the tar end marker comes before it.
	if _, err := io.Copy(io.Discard, zr); err != nil {
		return Digest{}, fmt.Errorf("read archive: %w", err)
	}
	if _, err := io.Copy(io.Discard, tee); err != nil {
		return Digest{}, err
	}
	// Directory modes are set last: a mode without the write bit would block the children.
	slices.SortFunc(dirs, func(a, b dirMode) int { return len(b.name) - len(a.name) })
	for _, d := range dirs {
		if err := root.Chmod(d.name, d.mode); err != nil {
			return Digest{}, err
		}
	}
	return Digest{SHA256: hex.EncodeToString(h.Sum(nil)), SizeBytes: c.n}, nil
}

func extractEntry(root *os.Root, hdr *tar.Header, name string, body io.Reader) error {
	switch hdr.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(name, 0o755)
	case tar.TypeReg:
		if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
			return err
		}
		f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, body); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		return root.Chmod(name, fs.FileMode(hdr.Mode).Perm())
	case tar.TypeSymlink:
		// root does not check where a new symlink points, only what is reached through it.
		if path.IsAbs(hdr.Linkname) || !filepath.IsLocal(filepath.Join(filepath.Dir(filepath.FromSlash(name)), filepath.FromSlash(hdr.Linkname))) {
			return errors.New("symlink points out of the data dir")
		}
		if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
			return err
		}
		return root.Symlink(hdr.Linkname, name)
	default:
		return fmt.Errorf("unsupported type %q", string(hdr.Typeflag))
	}
}

// ClearDir removes everything in dir except lost+found. It does not remove dir.
func ClearDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == lostAndFound {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
