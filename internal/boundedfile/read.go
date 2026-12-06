package boundedfile

import (
	"fmt"
	"io"
)

// Read reads at most max bytes from a regular file, using the same handle
// for the size check and the read.
func Read(path string, max int64) ([]byte, error) {
	f, err := openRead(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: expected a regular file", path)
	}
	if info.Size() > max {
		return nil, fmt.Errorf("%s: file exceeds %d bytes", path, max)
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("%s: file exceeds %d bytes", path, max)
	}
	return data, nil
}
