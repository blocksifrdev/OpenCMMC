//go:build !unix

package boundedfile

import "os"

func openRead(path string) (*os.File, error) {
	return os.Open(path)
}
