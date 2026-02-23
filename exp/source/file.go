package source

import (
	"io"
	"os"
)

// FileSource is a file-backed source that reads directly from an open file.
// The owner must call Close when finished.
type FileSource struct {
	name string
	f    *os.File
	size int64
}

// OpenFile is part of the experimental JSONKit API.
func OpenFile(path string) (*FileSource, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	return &FileSource{
		name: path,
		f:    f,
		size: fi.Size(),
	}, nil
}

func (s *FileSource) Name() string {
	if s == nil {
		return ""
	}
	return s.name
}

func (s *FileSource) Len() int64 {
	if s == nil {
		return 0
	}
	return s.size
}

func (s *FileSource) Revision() Revision {
	return 0
}

func (s *FileSource) ReadAt(p []byte, off int64) (int, error) {
	if s == nil {
		return 0, &RangeError{Kind: RangeErrorNilSource, Start: off, End: off + int64(len(p)), Len: 0}
	}
	if off < 0 {
		return 0, &RangeError{Kind: RangeErrorNegativeOffset, Start: off, End: off + int64(len(p)), Len: s.Len()}
	}
	if off > s.Len() {
		return 0, &RangeError{Kind: RangeErrorOutOfBounds, Start: off, End: off + int64(len(p)), Len: s.Len()}
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off == s.Len() {
		return 0, io.EOF
	}

	return s.f.ReadAt(p, off)
}

func (s *FileSource) Close() error {
	if s == nil || s.f == nil {
		return nil
	}
	return s.f.Close()
}
