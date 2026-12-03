package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func universalRecoveryFixture(t *testing.T) *localUI {
	t.Helper()
	u := testUI(t)
	if err := u.startUniversal(universalPost("/universal/start", url.Values{"framework": {"pci", "hipaa"}})); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"pci", "hipaa"} {
		if err := u.addUniversalRequirement(universalPost("/universal/requirement", url.Values{"framework": {f}, "edition": {"Synthetic edition"}, "reference": {"TEST-ACCESS"}, "title": {"Synthetic criterion"}, "topic": {"access"}})); err != nil {
			t.Fatal(err)
		}
	}
	var b bytes.Buffer
	form := multipart.NewWriter(&b)
	for k, v := range map[string]string{"topic": "access", "label": "Synthetic access evidence", "approved": "yes"} {
		if err := form.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	f, err := form.CreateFormFile("file", "synthetic.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("synthetic QA evidence")); err != nil {
		t.Fatal(err)
	}
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/universal/evidence", &b)
	req.Header.Set("Content-Type", form.FormDataContentType())
	if err = u.attachUniversalEvidence(req); err != nil {
		t.Fatal(err)
	}
	ws, err := u.readUniversal()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ws.Requirements {
		decision := "GAP"
		if r.Framework == "pci" {
			decision = "REVIEWED_SUPPORTING"
		}
		if err = u.reviewUniversal(universalPost("/universal/review", url.Values{"framework": {r.Framework}, "requirement": {r.ID}, "decision": {decision}, "reviewer": {"Synthetic reviewer"}, "rationale": {"Synthetic review only"}, "evidence": {ws.Evidence[0].ID}})); err != nil {
			t.Fatal(err)
		}
	}
	if err = u.setUniversalImpact(universalPost("/universal/impact", url.Values{"topic": {"access"}, "impact": {"HIGH"}})); err != nil {
		t.Fatal(err)
	}
	return u
}
func TestUniversalBackupRoundTrip(t *testing.T) {
	u := universalRecoveryFixture(t)
	original, err := universalCollect(u, universalBackupLimit)
	if err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "universal.zip")
	var out bytes.Buffer
	if err = universalBackupCommand([]string{"universal-backup", "--data-dir", u.root, "--archive", archive}, &out); err != nil {
		t.Fatal(err)
	}
	if err = universalBackupCommand([]string{"universal-verify-backup", "--archive", archive}, &out); err != nil {
		t.Fatal(err)
	}
	if _, err = snapshotLoad(archive); err == nil {
		t.Fatal("universal archive accepted as CMMC archive")
	}
	dest := filepath.Join(t.TempDir(), "restored")
	if err = universalBackupCommand([]string{"universal-restore-backup", "--archive", archive, "--out-dir", dest}, &out); err != nil {
		t.Fatal(err)
	}
	restored, err := universalCollect(&localUI{root: dest}, universalBackupLimit)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, restored) {
		t.Fatal("restore changed workspace or evidence bytes")
	}
	if err = universalBackupCommand([]string{"universal-restore-backup", "--archive", archive, "--out-dir", dest}, &out); err == nil {
		t.Fatal("overwrite permitted")
	}
	again, err := universalCollect(&localUI{root: dest}, universalBackupLimit)
	if err != nil || !reflect.DeepEqual(original, again) {
		t.Fatal("existing restore changed")
	}
}
func TestUniversalBackupRejectsInvalidMembers(t *testing.T) {
	u := universalRecoveryFixture(t)
	files, err := universalCollect(u, universalBackupLimit)
	if err != nil {
		t.Fatal(err)
	}
	verify := func(files map[string][]byte, schema string, limit int64) error {
		var b bytes.Buffer
		if err := snapshotWriteArchiveSchema(&b, files, schema); err != nil {
			return err
		}
		z, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil {
			return err
		}
		_, err = universalLoadArchive(z, limit)
		return err
	}
	if err = verify(files, universalBackupSchema, universalBackupLimit); err != nil {
		t.Fatal(err)
	}
	if err = verify(files, snapshotSchema, universalBackupLimit); err == nil {
		t.Fatal("wrong schema accepted")
	}
	if err = verify(files, universalBackupSchema, 1); err == nil {
		t.Fatal("size limit ignored")
	}
	for _, name := range []string{
		"../workspace.json", "/workspace.json", "C:workspace.json", "C:/workspace.json",
		`\server\share\workspace.json`, `evidence\evidence-0123456789abcdef0123456789abcdef.bin`,
		"evidence/evidence-../x.bin", "evidence//evidence-0123456789abcdef0123456789abcdef.bin",
		"evidence/./evidence-0123456789abcdef0123456789abcdef.bin",
		"evidence/evidence-0123456789ABCDEF0123456789ABCDEF.bin",
		"workspace.json:other", "workspace.json.", "workspace.json ", "WORKSPACE.JSON",
		"evidence/NUL.bin", "evidence/COM1.bin", "unreferenced.bin",
	} {
		files[name] = []byte("unsafe")
		if err = verify(files, universalBackupSchema, universalBackupLimit); err == nil {
			t.Fatalf("accepted %s", name)
		}
		delete(files, name)
	}
	for name := range files {
		if strings.HasPrefix(name, "evidence/") {
			files[name] = []byte("changed evidence")
			break
		}
	}
	if err = verify(files, universalBackupSchema, universalBackupLimit); err == nil {
		t.Fatal("recomputed manifest concealed evidence mismatch")
	}
	dest := testUI(t)
	if err = universalRestoreFiles(dest, files); err == nil {
		t.Fatal("invalid restore allowed")
	}
	if _, err = os.Lstat(filepath.Join(dest.root, "universal-compliance")); !os.IsNotExist(err) {
		t.Fatal("invalid restore created a workspace")
	}
}
func TestUniversalBrowserBackupAndRestore(t *testing.T) {
	u := universalRecoveryFixture(t)
	post := func(ui *localUI, path string, values url.Values, origin string) *httptest.ResponseRecorder {
		return uiRequest(t, ui, http.MethodPost, path, values, true, origin)
	}
	if r := post(u, "/universal/backup", url.Values{"csrf": {u.secret}}, "http://127.0.0.1:8765"); r.Header().Get("Content-Type") == "application/zip" {
		t.Fatal("backup without consent")
	}
	if r := post(u, "/universal/backup", url.Values{"csrf": {u.secret}, "approved": {"yes"}}, "https://external.invalid"); r.Code != http.StatusForbidden {
		t.Fatal("cross-origin export allowed")
	}
	r := post(u, "/universal/backup", url.Values{"csrf": {u.secret}, "approved": {"yes"}}, "http://127.0.0.1:8765")
	if r.Code != http.StatusOK || r.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("backup failed: %d", r.Code)
	}
	archive := append([]byte(nil), r.Body.Bytes()...)
	restore := func(ui *localUI, approved, token string) *httptest.ResponseRecorder {
		var b bytes.Buffer
		form := multipart.NewWriter(&b)
		for k, v := range map[string]string{"csrf": token, "approved": approved} {
			if err := form.WriteField(k, v); err != nil {
				t.Fatal(err)
			}
		}
		f, err := form.CreateFormFile("archive", "backup.zip")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(archive); err != nil {
			t.Fatal(err)
		}
		if err = form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8765/universal/restore", &b)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Origin", "http://127.0.0.1:8765")
		req.AddCookie(&http.Cookie{Name: ui.sessionCookieName(), Value: ui.secret})
		out := httptest.NewRecorder()
		ui.ServeHTTP(out, req)
		return out
	}
	dest := testUI(t)
	if r := restore(dest, "yes", "wrong"); r.Code != http.StatusConflict {
		t.Fatal("invalid CSRF restore accepted")
	}
	if r := restore(dest, "no", dest.secret); r.Code == http.StatusSeeOther {
		t.Fatal("restore without consent")
	}
	if _, err := os.Lstat(filepath.Join(dest.root, "universal-compliance")); !os.IsNotExist(err) {
		t.Fatal("denied restore created workspace")
	}
	if r := restore(dest, "yes", dest.secret); r.Code != http.StatusSeeOther {
		t.Fatalf("restore failed: %d", r.Code)
	}
	a, err := universalCollect(u, universalBackupLimit)
	if err != nil {
		t.Fatal(err)
	}
	b, err := universalCollect(dest, universalBackupLimit)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("browser restore changed bytes")
	}
	if r := restore(dest, "yes", dest.secret); r.Code == http.StatusSeeOther {
		t.Fatal("overwrite permitted")
	}
}

func TestUniversalBackupDestinationBoundary(t *testing.T) {
	u := testUI(t)
	inside := filepath.Join(u.root, "evidence", "backup.zip")
	if _, _, err := universalBackupPaths(u.root, inside); err == nil {
		t.Fatal("nested live destination accepted")
	}
	outside := filepath.Join(t.TempDir(), "backup.zip")
	if _, _, err := universalBackupPaths(u.root, outside); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(filepath.Join(u.root, "evidence"), alias); err == nil {
		if _, _, err = universalBackupPaths(u.root, filepath.Join(alias, "backup.zip")); err == nil {
			t.Fatal("aliased live destination accepted")
		}
	}
}

func TestUniversalRestoreRejectsInvalidZIPBeforeCreatingDestination(t *testing.T) {
	files, err := universalCollect(universalRecoveryFixture(t), universalBackupLimit)
	if err != nil {
		t.Fatal(err)
	}
	manifest := snapshotBuildManifest(files)
	manifest.Schema = universalBackupSchema
	for _, tc := range []struct {
		name string
		want string
	}{
		{"duplicate", "duplicate archive member"},
		{"manifest", "manifest integrity failure"},
		{"oversized", "oversized universal backup member"},
		{"symlink", "unsafe or oversized universal backup member"},
		{"traversal", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			archive := filepath.Join(parent, "backup.zip")
			output, err := os.Create(archive)
			if err != nil {
				t.Fatal(err)
			}
			writer := zip.NewWriter(output)
			add := func(name string, b []byte, mode os.FileMode) {
				t.Helper()
				header := &zip.FileHeader{Name: name, Method: zip.Deflate}
				header.SetMode(mode)
				member, err := writer.CreateHeader(header)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = member.Write(b); err != nil {
					t.Fatal(err)
				}
			}
			for name, b := range files {
				switch {
				case name == "workspace.json" && tc.name == "manifest":
					add(name, append(append([]byte(nil), b...), ' '), 0600)
				case name == "workspace.json" && tc.name == "oversized":
					add(name, make([]byte, universalStateLimit+1), 0600)
				case name == "workspace.json" && tc.name == "symlink":
					add(name, b, os.ModeSymlink|0600)
				default:
					add(name, b, 0600)
				}
			}
			switch tc.name {
			case "duplicate":
				add("workspace.json", files["workspace.json"], 0600)
			case "traversal":
				add("../escaped.bin", []byte("unexpected"), 0600)
			}
			raw, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			add("MANIFEST.json", raw, 0600)
			if err = writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err = output.Close(); err != nil {
				t.Fatal(err)
			}

			dest := filepath.Join(parent, "recovered")
			err = universalBackupCommand([]string{"universal-restore-backup", "--archive", archive, "--out-dir", dest}, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("restore returned %v, want rejection %q", err, tc.want)
			}
			entries, err := os.ReadDir(parent)
			if err != nil || len(entries) != 1 || entries[0].Name() != "backup.zip" {
				t.Fatalf("unexpected recovery side effects: %v, %v", entries, err)
			}
		})
	}
}
