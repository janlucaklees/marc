package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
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
	return runMarcWithTemplate(t, "", content, args...)
}

// runMarcWithTemplate does the same with a default template of the user's.
func runMarcWithTemplate(t *testing.T, template, content string, args ...string) result {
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

	if template != "" {
		folder := filepath.Join(dir, "config", "marc", "templates", "default")
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "template.html"), []byte(template), 0o644); err != nil {
			t.Fatal(err)
		}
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

// ownTemplate is a design unlike the starter's: a wide left margin, large
// text, and print rules that must not reach a PDF without pages.
const ownTemplate = `<!DOCTYPE html>
<html><head><title>t</title><style>
body { margin: 0; padding: 40px 40px 40px 300px; font-size: 32px; min-height: 100vh; }
@media print { body { padding: 0; font-size: 8px; } }
</style></head><body>$body$</body></html>
`

// wordBox returns the left edge and the height of a word in the PDF, in points.
func wordBox(t *testing.T, pdf, word string) (left, height float64) {
	t.Helper()
	out, err := exec.Command("pdftotext", "-bbox", pdf, "-").Output()
	if err != nil {
		t.Fatalf("pdftotext: %v", err)
	}
	m := regexp.MustCompile(`xMin="([\d.]+)" yMin="([\d.]+)" xMax="[\d.]+" yMax="([\d.]+)">` + word + `<`).FindStringSubmatch(string(out))
	if m == nil {
		t.Fatalf("%q is not in the PDF:\n%s", word, out)
	}
	var n [3]float64
	for i := range n {
		if n[i], err = strconv.ParseFloat(m[i+1], 64); err != nil {
			t.Fatal(err)
		}
	}
	return n[0], n[2] - n[1]
}

func TestMarc_unpagedKeepsTheUsersDesign(t *testing.T) {
	r := runMarcWithTemplate(t, ownTemplate, "Hello\n", "-u")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	left, height := wordBox(t, r.pdf, "Hello")
	// 300 px are 225 pt, and text of 32 px is at least 24 pt tall.
	if left < 224 || left > 230 {
		t.Errorf("the text starts at %.0f pt, want the template's 225", left)
	}
	if height < 24 {
		t.Errorf("the text is %.0f pt tall, want the template's 24 or more", height)
	}
	if got := pages(t, r.pdf); got != "1" {
		t.Errorf("-u made %s pages, want 1", got)
	}
}

func TestMarc_newpageDirectlyBelowText(t *testing.T) {
	r := runMarc(t, "Before\n\\newpage\nAfter\n")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	if got := pages(t, r.pdf); got != "2" {
		t.Errorf("got %s pages, want 2", got)
	}
	if got := text(t, r.pdf); strings.Contains(got, "pagebreak") {
		t.Errorf("the page break is printed as text:\n%s", got)
	}
}

func TestMarc_unpagedCodeStartsAtTheLeft(t *testing.T) {
	r := runMarc(t, "Hello\n\n```python\nimport os\n```\n", "-u")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	text, _ := wordBox(t, r.pdf, "Hello")
	code, _ := wordBox(t, r.pdf, "import")
	// The box around the code has a small padding of its own.
	if code-text > 25 {
		t.Errorf("the code starts %.0f pt right of the text", code-text)
	}
}

func TestMarc_unpagedFollowsTheTemplatesOtherRules(t *testing.T) {
	long := "Hello\n\n" + strings.Repeat("Some words to fill the page.\n\n", 80) + "Goodbye\n"
	for name, style := range map[string]string{
		"rules for phones":  `<style>body{margin:0;padding:100px} @media screen and (max-width:768px){body{padding:16px}}</style>`,
		"rules for screens": `<style>body{margin:0;padding:16px} @media (min-width:768px){body{padding:100px}}</style>`,
		"a print element":   `<style>body{margin:0;padding:100px}</style><style media="print">body{padding:0;font-size:8px}</style>`,
	} {
		t.Run(name, func(t *testing.T) {
			template := "<!DOCTYPE html><html><head><title>t</title>" + style + "</head><body>$body$</body></html>"
			r := runMarcWithTemplate(t, template, long, "-u")
			if r.err != nil {
				t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
			}
			if got := pages(t, r.pdf); got != "1" {
				t.Errorf("-u made %s pages, want 1", got)
			}
			if left, _ := wordBox(t, r.pdf, "Hello"); left < 74 || left > 78 {
				t.Errorf("the text starts at %.0f pt, want the template's 75", left)
			}
		})
	}
}

func TestMarc_newpageNextToCode(t *testing.T) {
	for name, c := range map[string]struct{ input, pages, shown string }{
		"in a code block":                {"```tex\n\\newpage\n```\n", "1", `\newpage`},
		"in a code block, with braces":   {"```tex\n\\newpage{}\n```\n", "1", `\newpage{}`},
		"in a sentence":                  {"Write `\\newpage` here.\n", "1", `\newpage`},
		"in code indented by a tab":      {"Text\n\n\tls\n\t\\newpage\n", "1", `\newpage`},
		"after code in a list":           {"- ```sh\n  ls\n  ```\n\n\\newpage\n\nAfter\n", "2", "After"},
		"after code in three backticks":  {"```marc -u``` is a command.\n\n\\newpage\n\nAfter\n", "2", "After"},
		"twice, with an empty page":      {"Before\n\n\\newpage\n\\newpage\n\nAfter\n", "3", "After"},
		"directly below a list":          {"- one\n- two\n\\newpage\n\nAfter\n", "2", "After"},
		"directly above a link":          {"Before\n\n\\newpage\n[link](https://example.com) After\n", "2", "link"},
		"next to other TeX":              {"Before\n\n\\vspace{1cm}\n\\newpage\n\nAfter\n", "2", "After"},
		"with empty braces":              {"Before\n\n\\newpage{}\n\nAfter\n", "2", "After"},
		"in a quote":                     {"> Before\n>\n> \\newpage\n>\n> After\n", "2", "After"},
		"at the end of a line of a list": {"- one\n\n\\newpage\n\n- two\n", "2", "two"},
	} {
		t.Run(name, func(t *testing.T) {
			r := runMarc(t, c.input)
			if r.err != nil {
				t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
			}
			if got := pages(t, r.pdf); got != c.pages {
				t.Errorf("got %s pages, want %s", got, c.pages)
			}
			if got := text(t, r.pdf); !strings.Contains(got, c.shown) {
				t.Errorf("%q is missing:\n%s", c.shown, got)
			}
		})
	}
}

func TestMarc_unpagedKeepsFullWidthPicturesOnOnePage(t *testing.T) {
	svg := "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 16 9' style='width:100%;display:block'><rect width='16' height='9'/></svg>\n\n"
	template := "<!DOCTYPE html><html><head><title>t</title><style>body{margin:0;padding:40px}</style></head><body>$body$</body></html>"
	r := runMarcWithTemplate(t, template, strings.Repeat(svg, 6)+"Goodbye\n", "-u")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	if got := pages(t, r.pdf); got != "1" {
		t.Errorf("-u made %s pages, want 1", got)
	}
}

func TestMarc_unpagedGrowsWithAWideTable(t *testing.T) {
	row := strings.Repeat("| Averylongword ", 14) + "| Last |\n"
	r := runMarc(t, row+strings.Repeat("|---", 15)+"|\n"+row, "-u")
	if r.err != nil {
		t.Fatalf("marc failed: %v\n%s", r.err, r.stderr)
	}
	left, _ := wordBox(t, r.pdf, "Last")
	info, err := exec.Command("pdfinfo", r.pdf).Output()
	if err != nil {
		t.Fatal(err)
	}
	width, err := strconv.ParseFloat(regexp.MustCompile(`Page size:\s+([\d.]+)`).FindStringSubmatch(string(info))[1], 64)
	if err != nil {
		t.Fatal(err)
	}
	if left+20 > width {
		t.Errorf("the last column starts at %.0f pt on a page %.0f pt wide", left, width)
	}
}

func TestMarc_unpagedShowsWhyTheBrowserFailed(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "browser")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho boom >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := printUnpaged(bin, "x.html", "x.pdf", t.TempDir(), os.Stderr)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("the browser's own message is missing: %v", err)
	}
}
