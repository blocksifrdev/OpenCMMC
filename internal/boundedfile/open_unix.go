//go:build unix

package boundedfile

import (
	"os"
	"syscall"
)

func openRead(path string) (*os.File, error) {
	// A FIFO must not wait for a writer before Read can check its type.
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
