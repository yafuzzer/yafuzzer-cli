package project

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

const MaxObject int64 = 256 << 20

type Object struct {
	Path, Digest string
	Size         int64
}

func (l Local) hash(rel string, dst io.Writer) (Object, error) {
	return l.hashLimit(rel, dst, MaxObject)
}

func (l Local) hashLimit(rel string, dst io.Writer, limit int64) (Object, error) {
	f, e := l.open(rel)
	if e != nil {
		return Object{}, e
	}
	defer f.Close()
	before, e := f.Stat()
	if e != nil {
		return Object{}, e
	}
	if !before.Mode().IsRegular() || before.Size() > limit {
		return Object{}, fmt.Errorf("invalid file or larger than %d MiB: %s", limit>>20, rel)
	}
	h := sha256.New()
	size, e := io.Copy(io.MultiWriter(dst, h), io.LimitReader(f, limit+1))
	if e != nil {
		return Object{}, e
	}
	after, e := f.Stat()
	if e != nil {
		return Object{}, e
	}
	if size != before.Size() || after.Size() != size || !before.ModTime().Equal(after.ModTime()) {
		return Object{}, fmt.Errorf("%s changed during read", rel)
	}
	return Object{rel, fmt.Sprintf("%x", h.Sum(nil)), size}, nil
}

// Snapshot missing files in private, unlinked storage before sending bytes.
func (l Local) Snapshot(o Object) (*os.File, error) {
	tmp, e := os.CreateTemp("", "yaf-upload-*")
	if e != nil {
		return nil, e
	}
	if e = os.Remove(tmp.Name()); e != nil {
		tmp.Close()
		return nil, e
	}
	got, e := l.hash(o.Path, tmp)
	if e == nil && got != o {
		e = fmt.Errorf("%s changed since planning", o.Path)
	}
	if e == nil {
		_, e = tmp.Seek(0, 0)
	}
	if e != nil {
		tmp.Close()
		return nil, e
	}
	return tmp, nil
}
