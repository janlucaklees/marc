package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// pandocInputFormat is the pandoc reader (plus extensions) used for
// the input Markdown. Pandoc's markdown only starts a list after a
// blank line, so a list directly below a paragraph would otherwise be
// folded into that paragraph as inline text.
const pandocInputFormat = "markdown+lists_without_preceding_blankline"

// pagebreakFilter is the pandoc filter that handles `\newpage`.
//
//go:embed pagebreak.lua
var pagebreakFilter []byte

// RenderOptions bundles everything needed to render a single Markdown
// file to PDF.
type RenderOptions struct {
	InputPath    string
	OutputPath   string
	TemplatePath string
	PandocBin    string
	ChromiumBin  string
	Unpaged      bool
	// Warnings receives a line for everything the user should know about
	// a PDF that was made nevertheless.
	Warnings io.Writer
}

// Render runs the full pandoc -> Chromium pipeline: it reads
// InputPath, extracts a document title,
// invokes pandoc against TemplatePath to produce a self-contained
// HTML file, invokes Chromium in headless mode to print that HTML to
// PDF, and moves the result to OutputPath. Intermediate files live in
// a temp directory that is removed before Render returns.
func Render(opts RenderOptions) error {
	raw, err := os.ReadFile(opts.InputPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", opts.InputPath, err)
	}

	title := ExtractTitle(string(raw))

	tmpDir, err := os.MkdirTemp("", "marc-*")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	htmlPath := filepath.Join(tmpDir, "output.html")

	filterPath := filepath.Join(tmpDir, "pagebreak.lua")
	if err := os.WriteFile(filterPath, pagebreakFilter, 0o644); err != nil {
		return err
	}

	pandocArgs := []string{
		"--from", pandocInputFormat,
		"--lua-filter", filterPath,
		"--template", opts.TemplatePath,
		"--embed-resources",
		"--standalone",
		"-o", htmlPath,
	}
	if title != "" {
		pandocArgs = append(pandocArgs, "-M", "title="+title)
	}
	pandocCmd := exec.Command(opts.PandocBin, pandocArgs...)
	// Run from the input file's directory so relative asset paths
	// (e.g. local images) in the Markdown resolve the same way they
	// would if you ran pandoc by hand from that directory - matching
	// render.sh, which always ran pandoc from the project dir.
	pandocCmd.Dir = filepath.Dir(opts.InputPath)
	pandocCmd.Stdin = strings.NewReader(MarkNewpages(string(raw)))
	if out, err := pandocCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pandoc failed: %w\n%s", err, out)
	}

	tmpPDFPath := filepath.Join(tmpDir, "output.pdf")
	if opts.Unpaged {
		err = printUnpaged(opts.ChromiumBin, htmlPath, tmpPDFPath, tmpDir, opts.Warnings)
	} else {
		err = printPaged(opts.ChromiumBin, htmlPath, tmpPDFPath)
	}
	if err != nil {
		return err
	}

	if err := moveFile(tmpPDFPath, opts.OutputPath); err != nil {
		return fmt.Errorf("moving rendered PDF to %s: %w", opts.OutputPath, err)
	}
	return nil
}

// printPaged prints the HTML file to a PDF with the pages the template asks
// for.
func printPaged(chromiumBin, htmlPath, pdfPath string) error {
	chromiumArgs := []string{
		"--headless",
		"--disable-gpu",
		"--no-sandbox",
		"--run-all-compositor-stages-before-draw",
		"--no-pdf-header-footer",
		"--print-to-pdf-no-header",
		"--print-to-pdf=" + pdfPath,
		"file://" + htmlPath,
	}
	out, err := exec.Command(chromiumBin, chromiumArgs...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("chromium failed: %w\n%s", err, out)
	}
	if _, err := os.Stat(pdfPath); err != nil {
		return fmt.Errorf("chromium exited successfully but produced no PDF; its output:\n%s", out)
	}
	return nil
}

// moveFile moves src to dst, falling back to copy+remove if a direct
// rename fails - os.Rename can't cross filesystem boundaries, and the
// system temp dir (where src lives) is commonly a different
// filesystem (e.g. tmpfs) than the destination.
func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return err
	}
	return os.Remove(src)
}
