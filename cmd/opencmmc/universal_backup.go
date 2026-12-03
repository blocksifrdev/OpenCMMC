package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const universalBackupSchema = "opencmmc.universal.backup.v1"
const universalStateLimit int64 = 12 << 20
const universalBackupLimit int64 = universalStateLimit + universalMaxEvidence*universalMaxFile + (1 << 20)
const universalBrowserBackupLimit int64 = 64 << 20
const universalManifestLimit int64 = 1 << 20

func universalBackupName(id string) string { return "evidence/evidence-" + id + ".bin" }
func universalBackupMemberLimit(name string) int64 {
	// The format uses literal names and lowercase hexadecimal IDs.
	// This grammar also excludes Windows device names, streams and volumes.
	if !fs.ValidPath(name) {
		return 0
	}
	if name == "workspace.json" {
		return universalStateLimit
	}
	if name == "MANIFEST.json" {
		return universalManifestLimit
	}
	if strings.HasPrefix(name, "evidence/evidence-") && strings.HasSuffix(name, ".bin") &&
		universalID(strings.TrimSuffix(strings.TrimPrefix(name, "evidence/evidence-"), ".bin")) {
		return universalMaxFile
	}
	return 0
}
func universalBackupValidate(files map[string][]byte) (universalWorkspace, error) {
	var ws universalWorkspace
	raw, ok := files["workspace.json"]
	if !ok || len(raw) == 0 || int64(len(raw)) > universalStateLimit {
		return ws, errors.New("missing or oversized universal workspace")
	}
	if err := json.Unmarshal(raw, &ws); err != nil {
		return ws, err
	}
	if err := validateUniversal(ws); err != nil {
		return ws, err
	}
	if len(files) != len(ws.Evidence)+1 {
		return ws, errors.New("backup files do not match the evidence library")
	}
	for _, e := range ws.Evidence {
		b, ok := files[universalBackupName(e.ID)]
		if !ok || len(b) == 0 || len(b) > universalMaxFile || snapshotDigest(b) != e.SHA256 {
			return ws, errors.New("missing, oversized or changed evidence; preserve original workspace")
		}
		if err := validateProviderMetadata(e); err != nil {
			return ws, err
		}
	}
	return ws, nil
}
func universalCollect(u *localUI, limit int64) (map[string][]byte, error) {
	root, err := u.universalRoot(false)
	if err != nil {
		return nil, err
	}
	confined, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer confined.Close()
	return universalCollectRoot(confined, limit)
}

func universalCollectRoot(root *os.Root, limit int64) (map[string][]byte, error) {
	raw, err := readSnapshotRootFile(root, "workspace.json", universalStateLimit)
	if err != nil {
		return nil, err
	}
	var ws universalWorkspace
	if err = json.Unmarshal(raw, &ws); err != nil {
		return nil, err
	}
	if err = validateUniversal(ws); err != nil {
		return nil, err
	}
	files := map[string][]byte{"workspace.json": raw}
	total := int64(len(raw))
	if total > limit {
		return nil, errors.New("workspace exceeds backup limit")
	}
	evidence, err := root.Lstat("evidence")
	if err != nil {
		return nil, err
	}
	if !evidence.IsDir() {
		return nil, errors.New("unsafe evidence directory")
	}
	entries, err := fs.ReadDir(root.FS(), "evidence")
	if err != nil {
		return nil, err
	}
	if len(entries) != len(ws.Evidence) {
		return nil, errors.New("unexpected evidence entries; preserve workspace and investigate before backup")
	}
	for _, e := range ws.Evidence {
		name := universalBackupName(e.ID)
		b, err := readSnapshotRootFile(root, name, universalMaxFile)
		if err != nil {
			return nil, err
		}
		total += int64(len(b))
		if total > limit {
			return nil, errors.New("workspace exceeds backup limit; use offline CLI for larger backups")
		}
		files[name] = b
	}
	if _, err = universalBackupValidate(files); err != nil {
		return nil, err
	}
	return files, nil
}
func universalLoadArchive(reader *zip.Reader, limit int64) (map[string][]byte, error) {
	if len(reader.File) > universalMaxEvidence+2 {
		return nil, errors.New("too many archive members")
	}
	files := map[string][]byte{}
	total := int64(0)
	for _, z := range reader.File {
		max := universalBackupMemberLimit(z.Name)
		if max == 0 || !z.Mode().IsRegular() || z.UncompressedSize64 > uint64(max) {
			return nil, errors.New("unsafe or oversized universal backup member")
		}
		if _, ok := files[z.Name]; ok {
			return nil, errors.New("duplicate archive member")
		}
		if z.UncompressedSize64 > uint64(limit-total) {
			return nil, errors.New("archive exceeds recovery limit")
		}
		rc, err := z.Open()
		if err != nil {
			return nil, err
		}
		b, readErr := io.ReadAll(io.LimitReader(rc, max+1))
		closeErr := rc.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if int64(len(b)) > max || uint64(len(b)) != z.UncompressedSize64 {
			return nil, errors.New("archive member size mismatch")
		}
		total += int64(len(b))
		files[z.Name] = b
	}
	raw, ok := files["MANIFEST.json"]
	if !ok {
		return nil, errors.New("missing universal backup manifest")
	}
	delete(files, "MANIFEST.json")
	var m snapshotManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if m.Schema != universalBackupSchema || len(m.Files) != len(files) {
		return nil, errors.New("wrong backup type or manifest count")
	}
	seen := map[string]bool{}
	for _, e := range m.Files {
		b, ok := files[e.Name]
		if !ok || seen[e.Name] || int64(len(b)) != e.Size || snapshotDigest(b) != e.SHA256 {
			return nil, errors.New("universal backup manifest integrity failure")
		}
		seen[e.Name] = true
	}
	if _, err := universalBackupValidate(files); err != nil {
		return nil, err
	}
	return files, nil
}
func universalReadArchive(path string) (map[string][]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > universalBackupLimit {
		return nil, errors.New("unsafe or oversized archive")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(st, opened) || !opened.Mode().IsRegular() || opened.Size() != st.Size() {
		return nil, errors.New("archive changed during open")
	}
	reader, err := zip.NewReader(f, opened.Size())
	if err != nil {
		return nil, err
	}
	return universalLoadArchive(reader, universalBackupLimit)
}

// Restore only into an absent universal directory. Validate all bytes before
// creating it. Never overwrite existing or partially damaged customer data.
func universalRestoreFiles(u *localUI, files map[string][]byte) error {
	st, err := os.Lstat(u.root)
	if err != nil {
		return err
	}
	parent, err := openRecoveryRoot(u.root, st)
	if err != nil {
		return err
	}
	defer parent.Close()
	return universalRestoreRoot(parent, files)
}

func universalRestoreRoot(parent *os.Root, files map[string][]byte) error {
	ws, err := universalBackupValidate(files)
	if err != nil {
		return err
	}
	return restoreNewDirectory(parent, "universal-compliance", func(root *os.Root) error {
		if err := root.Mkdir("evidence", 0700); err != nil {
			return err
		}
		if err := writeRecoveryFile(root, "workspace.json", files["workspace.json"]); err != nil {
			return err
		}
		for _, e := range ws.Evidence {
			name := universalBackupName(e.ID)
			if err := writeRecoveryFile(root, name, files[name]); err != nil {
				return err
			}
		}
		_, err := universalCollectRoot(root, universalBackupLimit)
		return err
	})
}

func (u *localUI) downloadUniversalBackup(w http.ResponseWriter, r *http.Request) error {
	if r.FormValue("approved") != "yes" {
		return errors.New("confirm approved encrypted backup storage")
	}
	// Reserve space for the manifest so an exported archive is also restorable.
	files, err := universalCollect(u, universalBrowserBackupLimit-universalManifestLimit)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err = snapshotWriteArchiveSchema(&out, files, universalBackupSchema); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="opencmmc-universal-backup.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(out.Bytes())
	return err
}
func (u *localUI) restoreUniversalUpload(r *http.Request) error {
	if r.FormValue("approved") != "yes" {
		return errors.New("confirm authorized recovery and encrypted storage")
	}
	f, _, err := r.FormFile("archive")
	if err != nil {
		return err
	}
	defer f.Close()
	// The normal HTTP body ceiling applies. Use the CLI for larger archives.
	b, err := io.ReadAll(io.LimitReader(f, maxUICSV+1))
	if err != nil {
		return err
	}
	if len(b) > maxUICSV {
		return errors.New("archive exceeds browser upload limit; use offline CLI")
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	files, err := universalLoadArchive(z, universalBrowserBackupLimit)
	if err != nil {
		return err
	}
	return universalRestoreFiles(u, files)
}

// Compare directory identities rather than path spelling: Windows can
// canonicalize case, short names and junction-backed temporary directories.
// Resolve parents and reject a destination anywhere inside the live root.
func universalBackupPaths(source, destination string) (string, string, error) {
	abs, err := filepath.Abs(source)
	if err != nil {
		return "", "", err
	}
	st, err := os.Lstat(abs)
	if err != nil {
		return "", "", err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return "", "", errors.New("unsafe source directory")
	}
	realRoot, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", "", err
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return "", "", err
	}
	resolved, err := os.Stat(realRoot)
	if err != nil {
		return "", "", err
	}
	if !os.SameFile(st, resolved) {
		return "", "", errors.New("source changed during resolution")
	}
	target, err := filepath.Abs(destination)
	if err != nil {
		return "", "", err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(target))
	if err != nil {
		return "", "", err
	}
	parent, err = filepath.Abs(parent)
	if err != nil {
		return "", "", err
	}
	for dir := parent; ; {
		info, e := os.Stat(dir)
		if e != nil {
			return "", "", e
		}
		if os.SameFile(resolved, info) {
			return "", "", errors.New("archive must be outside live workspace")
		}
		next := filepath.Dir(dir)
		if next == dir {
			break
		}
		dir = next
	}
	return realRoot, filepath.Join(parent, filepath.Base(target)), nil
}

func universalBackupCommand(args []string, out io.Writer) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	data := fs.String("data-dir", "", "local assessment parent directory; stop UI first")
	archive := fs.String("archive", "", "universal ZIP on approved encrypted storage")
	dest := fs.String("out-dir", "", "new assessment parent directory")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || *archive == "" {
		return errors.New("--archive required; no positional arguments")
	}
	switch args[0] {
	case "universal-backup":
		if *data == "" || *dest != "" {
			return errors.New("--data-dir and --archive required")
		}
		abs, err := filepath.Abs(*data)
		if err != nil {
			return err
		}
		realRoot, target, err := universalBackupPaths(abs, *archive)
		if err != nil {
			return err
		}
		files, err := universalCollect(&localUI{root: realRoot}, universalBackupLimit-universalManifestLimit)
		if err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		keep := false
		defer func() {
			if !keep {
				_ = os.Remove(target)
			}
		}()
		err = snapshotWriteArchiveSchema(f, files, universalBackupSchema)
		if e := f.Sync(); err == nil {
			err = e
		}
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return err
		}
		keep = true
		fmt.Fprintln(out, "PASS: universal workspace backup created. PLAINTEXT; keep on approved encrypted storage.")
	case "universal-verify-backup":
		if *data != "" || *dest != "" {
			return errors.New("verify requires only --archive")
		}
		if _, err := universalReadArchive(*archive); err != nil {
			return err
		}
		fmt.Fprintln(out, "PASS: archive structure, manifest and evidence bytes verified. Not proof of authenticity or compliance.")
	case "universal-restore-backup":
		if *dest == "" || *data != "" {
			return errors.New("--archive and new --out-dir required")
		}
		files, err := universalReadArchive(*archive)
		if err != nil {
			return err
		}
		target := filepath.Clean(*dest)
		parent, err := os.OpenRoot(filepath.Dir(target))
		if err != nil {
			return err
		}
		defer parent.Close()
		if err = restoreNewDirectory(parent, filepath.Base(target), func(root *os.Root) error {
			return universalRestoreRoot(root, files)
		}); err != nil {
			return err
		}
		fmt.Fprintln(out, "PASS: universal workspace restored into new parent directory. Protect plaintext files.")
	default:
		return errors.New("invalid universal backup command")
	}
	return nil
}
