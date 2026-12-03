package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRecoveryDirectoryRollback(t *testing.T) {
	parentPath := t.TempDir()
	parent, err := os.OpenRoot(parentPath)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()

	failure := errors.New("verification failed")
	err = restoreNewDirectory(parent, "recovery", func(root *os.Root) error {
		if err := writeRecoveryFile(root, "workspace.json", []byte("original")); err != nil {
			return err
		}
		if err := writeRecoveryFile(root, "workspace.json", []byte("replacement")); !errors.Is(err, os.ErrExist) {
			t.Fatalf("expected exclusive creation, got %v", err)
		}
		data, err := root.ReadFile("workspace.json")
		if err != nil || string(data) != "original" {
			t.Fatalf("existing data changed: %q, %v", data, err)
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("expected verification failure, got %v", err)
	}
	if entries, err := os.ReadDir(parentPath); err != nil || len(entries) != 0 {
		t.Fatalf("failed restore left files: %v, %v", entries, err)
	}
}

func TestRecoveryFileContainment(t *testing.T) {
	destination := t.TempDir()
	outside := t.TempDir()
	root, err := os.OpenRoot(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	reject := func(t *testing.T, name string) {
		t.Helper()
		if err := writeRecoveryFile(root, name, []byte("unexpected")); err == nil {
			t.Fatal("write outside recovery root succeeded")
		}
		entries, err := os.ReadDir(outside)
		if err != nil || len(entries) != 0 {
			t.Fatalf("outside directory changed: %v, %v", entries, err)
		}
	}

	t.Run("absolute", func(t *testing.T) {
		reject(t, filepath.Join(outside, "escaped.bin"))
	})
	t.Run("parent", func(t *testing.T) {
		reject(t, "../escaped.bin")
		if _, err := os.Lstat(filepath.Join(destination, "..", "escaped.bin")); !os.IsNotExist(err) {
			t.Fatalf("unexpected file outside destination: %v", err)
		}
	})
	t.Run("symlink", func(t *testing.T) {
		link := filepath.Join(destination, "symlink")
		if err := os.Symlink(outside, link); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("creating Windows symbolic links requires runner privileges: %v", err)
			}
			t.Fatal(err)
		}
		reject(t, "symlink/escaped.bin")
	})
	if runtime.GOOS == "windows" {
		t.Run("junction", func(t *testing.T) {
			link := filepath.Join(destination, "junction")
			if output, err := exec.Command("cmd.exe", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
				t.Fatalf("create directory junction: %v: %s", err, output)
			}
			reject(t, "junction/escaped.bin")
		})
	}
}

func TestSnapshotMemberRejectsWindowsStreams(t *testing.T) {
	for _, name := range []string{"evidence/evidence-test:stream.bin", "evidence/evidence-test\\other.bin", "evidence/evidence-test\x00.bin"} {
		if snapshotIsFileName(name) {
			t.Errorf("accepted invalid snapshot member %q", name)
		}
	}
}
