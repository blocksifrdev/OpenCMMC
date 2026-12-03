package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func openRecoveryRoot(path string, expected os.FileInfo) (*os.Root, error) {
	if !expected.IsDir() {
		return nil, errors.New("unsafe destination directory")
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(expected, actual) {
		root.Close()
		return nil, errors.New("directory changed during open")
	}
	return root, nil
}

// Keep creation, writes and cleanup relative to an open parent directory.
func restoreNewDirectory(parent *os.Root, name string, restore func(*os.Root) error) (err error) {
	if name == "." || name == ".." || !filepath.IsLocal(name) || filepath.Base(name) != name {
		return errors.New("invalid recovery directory name")
	}
	if err := parent.Mkdir(name, 0700); err != nil {
		return fmt.Errorf("restore requires an absent recovery directory: %w", err)
	}
	expected, err := parent.Lstat(name)
	if err != nil {
		return err
	}
	defer func() {
		if err == nil {
			return
		}
		current, statErr := parent.Lstat(name)
		if statErr == nil && os.SameFile(expected, current) {
			err = errors.Join(err, parent.RemoveAll(name))
		} else if !os.IsNotExist(statErr) {
			err = errors.Join(err, errors.New("recovery directory changed during rollback"))
		}
	}()
	if !expected.IsDir() {
		return errors.New("unsafe recovery directory")
	}
	root, err := parent.OpenRoot(name)
	if err != nil {
		return err
	}
	defer root.Close()
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(expected, actual) {
		return errors.New("recovery directory changed during open")
	}
	return restore(root)
}

func writeRecoveryFile(root *os.Root, name string, data []byte) error {
	f, err := root.OpenFile(filepath.FromSlash(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
