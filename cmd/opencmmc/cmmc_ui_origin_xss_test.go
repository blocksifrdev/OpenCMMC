package main

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Verify the output boundary independently of the header classification logic.
func TestUIOriginBlockedTemplateEscapesText(t *testing.T) {
    var out bytes.Buffer
    const input = "<diagnostic-marker>&"
    if err := localUIOriginBlockedHTML.Execute(&out, input); err != nil {
        t.Fatal(err)
    }
    if strings.Contains(out.String(), input) || !strings.Contains(out.String(), "&lt;diagnostic-marker&gt;&amp;") {
        t.Fatal("diagnostic must render as escaped text")
    }
}

func TestUIOriginRejectedHeadersNeverReflected(t *testing.T) {
    u := testUI(t)
    values := url.Values{"csrf": {u.secret}, "scope": {"PRIVATE-TEST-SCOPE"}, "level": {"1"}}
    req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8765/create", strings.NewReader(values.Encode()))
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    req.Header.Set("Origin", "https://private-origin.example")
    req.Header.Set("Sec-Fetch-Site", "<private-site-marker>")
    req.Header.Set("Sec-Fetch-Mode", "<private-mode-marker>")
    req.Header.Set("Sec-Fetch-Dest", "<private-dest-marker>")
    req.AddCookie(&http.Cookie{Name: u.sessionCookieName(), Value: u.sessionCookieValue()})
    out := httptest.NewRecorder()
    u.ServeHTTP(out, req)
    if out.Code != http.StatusForbidden || out.Header().Get("X-OpenCMMC-Form-Diagnostic") != "ORIGIN_MISMATCH" {
        t.Fatalf("expected origin refusal, got %d", out.Code)
    }
    const want = "origin=non-http; fetch-site=other; fetch-mode=other; fetch-dest=other"
    if got := out.Header().Get("X-OpenCMMC-Origin-Classification"); got != want {
        t.Fatalf("unexpected classification: %q", got)
    }
    if !strings.Contains(out.Body.String(), want) {
        t.Fatal("safe diagnostic missing from recovery page")
    }
    for _, value := range []string{"private-origin.example", "private-site-marker", "private-mode-marker", "private-dest-marker", "PRIVATE-TEST-SCOPE", u.secret} {
        if strings.Contains(out.Body.String(), value) || strings.Contains(out.Header().Get("X-OpenCMMC-Origin-Classification"), value) {
            t.Fatal("request data reflected in origin diagnostic")
        }
    }
    if _, err := os.Stat(filepath.Join(u.root, "state.json")); !os.IsNotExist(err) {
        t.Fatalf("rejected request changed state: %v", err)
    }
}
