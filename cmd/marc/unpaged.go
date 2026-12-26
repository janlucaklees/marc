package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Unpaged rendering produces a PDF with a single page that is exactly as tall
// as the document: marc loads it in Chromium, measures its height and prints
// it onto a page of that size.
const (
	unpagedWidthPx = 900

	// unpagedWidePaddingPx is the space to the right of something wider
	// than that.
	unpagedWidePaddingPx = 24

	// unpagedSlackPx keeps sub-pixel rounding from spilling onto a
	// second page.
	unpagedSlackPx = 4

	// maxPageHeightPx is the tallest page the PDF format allows: 14,400
	// points (200 inches), at Chromium's 96 px per inch.
	maxPageHeightPx = 200 * pxPerInch
	pxPerInch       = 96

	unpagedTimeout = 2 * time.Minute

	// unpagedCSS is the little that is needed on top of the template. It
	// never touches the look, which is the template's job.
	//
	// Long lines of code wrap, because a PDF can't scroll sideways. A body
	// as tall as the window would be as tall as the whole page when printed
	// and, with its margins, spill onto a second one. And with a page break,
	// \newpage included, the PDF would get a second page as tall as the
	// document. Pandoc underlines line numbers on the screen, since they are
	// links there.
	unpagedCSS = `html, body { height: auto !important; min-height: 0 !important; }
pre > code.sourceCode { white-space: pre-wrap; }
pre > code.sourceCode > span { display: inline-block; text-indent: -5em; padding-left: 5em; }
pre > code.sourceCode > span > a:first-child::before { text-decoration: none; }
* { break-before: auto !important; break-after: auto !important; }`

	// addStyleScript adds a stylesheet to the page; %s is its text, quoted.
	addStyleScript = `{
  const style = document.createElement('style');
  style.textContent = %s;
  document.head.append(style);
}`

	// settleScript waits until the fonts are there and the height has stayed
	// the same for a second, ten at most: Mermaid draws after the page has
	// loaded.
	settleScript = `(async () => {
  await document.fonts.ready;
  let height = -1, since = Date.now();
  const end = Date.now() + 10000;
  while (Date.now() < end && Date.now() - since < 1000) {
    const now = document.documentElement.scrollHeight;
    if (now !== height) { height = now; since = Date.now(); }
    await new Promise(done => setTimeout(done, 50));
  }
})()`
)

// printUnpaged prints the HTML file to a PDF of one page. It warns when that
// page is taller than the PDF format allows.
func printUnpaged(chromiumBin, htmlPath, pdfPath, tmpDir string, warnings io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), unpagedTimeout)
	defer cancel()
	pdf, err := renderUnpaged(ctx, chromiumBin, htmlPath, tmpDir, warnings)
	if ctx.Err() != nil {
		return fmt.Errorf("chromium did not finish within %s", unpagedTimeout)
	}
	if err != nil {
		return err
	}
	return os.WriteFile(pdfPath, pdf, 0o644)
}

func renderUnpaged(ctx context.Context, chromiumBin, htmlPath, tmpDir string, warnings io.Writer) ([]byte, error) {
	b, err := startBrowser(ctx, chromiumBin, filepath.Join(tmpDir, "profile"))
	if err != nil {
		return nil, fmt.Errorf("starting chromium: %w", err)
	}
	pdf, err := b.unpagedPDF(htmlPath, warnings)
	b.close()
	if err != nil {
		return nil, fmt.Errorf("chromium failed: %w\n%s", err, b.stderr.String())
	}
	return pdf, nil
}

func (b *browser) unpagedPDF(htmlPath string, warnings io.Writer) ([]byte, error) {
	setWindow := func(width, height int) error {
		return b.call("Emulation.setDeviceMetricsOverride", map[string]any{
			"width": width, "height": height, "deviceScaleFactor": 1, "mobile": false,
		}, nil)
	}

	if err := b.call("Page.enable", nil, nil); err != nil {
		return nil, err
	}
	// A PDF without pages is read on a screen, so it gets the template's
	// design for the screen. Printing would use the one for print.
	if err := b.call("Emulation.setEmulatedMedia", map[string]any{"media": "screen"}, nil); err != nil {
		return nil, err
	}
	if err := setWindow(unpagedWidthPx, 1000); err != nil {
		return nil, err
	}
	// The load event of the empty page may still be on its way.
	if err := b.evaluate("document.readyState === 'complete' || new Promise(done => addEventListener('load', done))", nil); err != nil {
		return nil, err
	}
	delete(b.events, "Page.loadEventFired")
	var navigated struct{ ErrorText string }
	if err := b.call("Page.navigate", map[string]any{"url": "file://" + htmlPath}, &navigated); err != nil {
		return nil, err
	}
	if navigated.ErrorText != "" {
		return nil, fmt.Errorf("loading the document: %s", navigated.ErrorText)
	}
	if err := b.waitFor("Page.loadEventFired"); err != nil {
		return nil, err
	}

	if err := b.addStyle(unpagedCSS); err != nil {
		return nil, err
	}
	if err := b.evaluate(settleScript, nil); err != nil {
		return nil, err
	}
	// Something too wide, a table with many columns for example, would be
	// cut off. The page grows with it, while the rest stays where it is.
	width := unpagedWidthPx
	var contentWidth int
	if err := b.evaluate("document.documentElement.scrollWidth", &contentWidth); err != nil {
		return nil, err
	}
	if contentWidth > width {
		if err := b.addStyle(fmt.Sprintf("html { width: %dpx !important; }", width)); err != nil {
			return nil, err
		}
		width = contentWidth + unpagedWidePaddingPx
	}

	// The document counts as at least as tall as the window.
	if err := setWindow(width, 1); err != nil {
		return nil, err
	}
	var height int
	if err := b.evaluate("Math.ceil(document.documentElement.scrollHeight)", &height); err != nil {
		return nil, err
	}
	if warning := TooTallWarning(height); warning != "" {
		_, _ = fmt.Fprintf(warnings, "marc: warning: %s\n", warning)
	}

	// The page size is set twice: as CSS, because the template may set
	// another one, and as an option, because rules for a certain width
	// (`@media (max-width: …)`) follow that one.
	page := height + unpagedSlackPx
	if err := b.addStyle(fmt.Sprintf("@page { size: %dpx %dpx !important; margin: 0 !important; }", width, page)); err != nil {
		return nil, err
	}
	var printed struct{ Data string }
	err := b.call("Page.printToPDF", map[string]any{
		"printBackground":   true,
		"preferCSSPageSize": true,
		"paperWidth":        float64(width) / pxPerInch,
		"paperHeight":       float64(page) / pxPerInch,
		"marginTop":         0, "marginBottom": 0, "marginLeft": 0, "marginRight": 0,
	}, &printed)
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(printed.Data)
}

func (b *browser) addStyle(css string) error {
	return b.evaluate(fmt.Sprintf(addStyleScript, strconv.Quote(css)), nil)
}

// TooTallWarning returns what to tell the user when a page for content
// of heightPx is taller than the PDF format allows, or "" when it fits.
func TooTallWarning(heightPx int) string {
	pagePx := heightPx + unpagedSlackPx
	if pagePx <= maxPageHeightPx {
		return ""
	}
	const metersPerPx = 0.0254 / pxPerInch
	return fmt.Sprintf("the page is %.1f m long, but the PDF format allows only %.1f m (200 inches). "+
		"Some viewers, Adobe Reader among them, may show it blank; leave out -u to get normal pages",
		float64(pagePx)*metersPerPx, maxPageHeightPx*metersPerPx)
}
