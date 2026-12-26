package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// These tests build marc and use it as its users do: a Markdown file in,
// a PDF out, made by the real pandoc and Chromium.

const report = `# Weekly report

All services were up.

| Service | Uptime |
|---|---|
| Shop | 99.9 % |

\newpage

## Next week

Nothing planned.
`

type result struct {
	pdf    string // path of the PDF next to the input
	stderr string
	err    error
}

// runMarc runs a fresh build of marc on a file with the given content, with
// a settings folder of its own.
func runMarc(t *testing.T, content string, args ...string) result {
	t.Helper()
	for _, tool := range []string{"pandoc", "pdfinfo", "pdftotext"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH", tool)
		}
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "marc")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("building marc: %v\n%s", err, out)
	}
	input := filepath.Join(dir, "report.md")
	if err := os.WriteFile(input, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, append(args, input)...)
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(dir, "config"))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	return result{pdf: filepath.Join(dir, "report.pdf"), stderr: stderr.String(), err: err}
}

func pages(t *testing.T, pdf string) string {
	t.Helper()
	out, err := exec.Command("pdfinfo", pdf).Output()
	if err != nil {
		t.Fatalf("pdfinfo: %v", err)
	}
	return regexp.MustCompile(`Pages:\s+(\d+)`).FindStringSubmatch(string(out))[1]
}

func text(t *testing.T, pdf string) string {
	t.Helper()
	out, err := exec.Command("pdftotext", pdf, "-").Output()
	if err != nil {
		t.Fatalf("pdftotext: %v", err)
	}
	return string(out)
}

func TestMarc_pages(t *testing.T) {
	r := runMarc(t, report)
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	if got := pages(t, r.pdf); got != "2" {
		t.Errorf("a report with one page break has %s pages, want 2", got)
	}
	if got := text(t, r.pdf); !strings.Contains(got, "99.9 %") || !strings.Contains(got, "Nothing planned.") {
		t.Errorf("text is missing from the PDF:\n%s", got)
	}
}

func TestMarc_unpaged(t *testing.T) {
	r := runMarc(t, report+strings.Repeat("\nOne more paragraph.\n", 60)+"\nThe end.\n", "-u")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	if got := pages(t, r.pdf); got != "1" {
		t.Errorf("-u made %s pages, want 1", got)
	}
	if !strings.Contains(text(t, r.pdf), "The end.") {
		t.Error("the end of the text is missing from the PDF")
	}
	if strings.Contains(r.stderr, "warning") {
		t.Errorf("unexpected warning: %s", r.stderr)
	}
}

func TestMarc_unpagedTooTall(t *testing.T) {
	if testing.Short() {
		t.Skip("in the full set only")
	}
	r := runMarc(t, strings.Repeat("One more paragraph.\n\n", 600)+"The end.\n", "-u")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	if !strings.Contains(r.stderr, "marc: warning: the page is ") {
		t.Errorf("no warning about the height: %s", r.stderr)
	}
	if got := pages(t, r.pdf); got != "1" {
		t.Errorf("-u made %s pages, want 1", got)
	}
	if !strings.Contains(text(t, r.pdf), "The end.") {
		t.Error("the end of the text is missing from the PDF")
	}
}

func TestMarc_emptyFile(t *testing.T) {
	if testing.Short() {
		t.Skip("in the full set only")
	}
	for _, args := range [][]string{nil, {"-u"}} {
		r := runMarc(t, "", args...)
		if r.err != nil {
			t.Fatalf("marc %v failed on an empty file: %v\n%s", args, r.err, r.stderr)
		}
		if got := pages(t, r.pdf); got != "1" {
			t.Errorf("marc %v made %s pages from an empty file, want 1", args, got)
		}
	}
}

func TestMarc_missingTemplate(t *testing.T) {
	r := runMarc(t, report, "-t", "nope")
	if r.err == nil {
		t.Fatal("marc accepted a template that does not exist")
	}
	if !strings.Contains(r.stderr, "nope") {
		t.Errorf("the message does not name the template: %s", r.stderr)
	}
}
