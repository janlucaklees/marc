package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Unpaged rendering produces a PDF with a single page that is exactly
// as tall as the document. Chromium's --print-to-pdf has no page-size
// flag, but it honors a CSS @page size, so Render measures the content
// height in a first headless pass and bakes it into @page for the
// second (print) pass.
const (
	// unpagedWidthPx is both the Chromium viewport width during
	// measurement and the PDF page width, so the layout is identical in
	// both passes.
	unpagedWidthPx = 900

	// unpagedSlackPx keeps sub-pixel rounding from spilling onto a
	// second page.
	unpagedSlackPx = 4

	// maxPageHeightPx is the tallest page the PDF format allows: 14,400
	// points (200 inches), at Chromium's 96 px per inch.
	maxPageHeightPx = 200 * 96

	// unpagedBaseCSS pins the on-screen look in the print pass too. It
	// is injected as plain (non-@media) CSS after the template's styles,
	// so it wins over a template's own @media print overrides. The
	// values mirror the starter template's screen layout.
	//
	// The sourceCode rules go the other way: pandoc's highlighting CSS
	// wraps long code lines only in @media print, which made the print
	// pass taller than the measured screen layout and pushed the end of
	// the document onto a second page. A PDF can't scroll, so they apply
	// that wrapping in both passes.
	//
	// The last rule switches off every page break, \newpage included: with
	// one the PDF would get a second page as tall as the whole document.
	unpagedBaseCSS = `html { width: 900px; }
body { padding: 3rem 1.5rem; font-size: 16px; }
main { max-width: 740px; }
pre > code.sourceCode { white-space: pre-wrap; }
pre > code.sourceCode > span { text-indent: -5em; padding-left: 5em; }
* { break-before: auto !important; break-after: auto !important; }`

	// measureScript stores the laid-out document height on <body>
	// shortly after load, giving async content (Mermaid) time to render.
	measureScript = `<script>
window.addEventListener('load', function () {
  setTimeout(function () {
    document.body.setAttribute('data-marc-height', String(Math.ceil(document.documentElement.scrollHeight)));
  }, 1000);
});
</script>`
)

var measuredHeightRe = regexp.MustCompile(`data-marc-height="(\d+)"`)

// MeasurementHTML returns html prepared for the measuring pass: the
// unpaged base CSS plus the script that records the document height.
func MeasurementHTML(html string) (string, error) {
	withCSS, err := insertBefore(html, "</head>", "<style>\n"+unpagedBaseCSS+"\n</style>\n", strings.Index)
	if err != nil {
		return "", err
	}
	// The last "</body>", because embedded scripts (e.g. Mermaid) can
	// contain that string before the real closing tag.
	return insertBefore(withCSS, "</body>", measureScript+"\n", strings.LastIndex)
}

// UnpagedHTML returns html with the unpaged base CSS and a single
// @page sized to heightPx (plus slack) injected.
func UnpagedHTML(html string, heightPx int) (string, error) {
	css := fmt.Sprintf("<style>\n%s\n@page { size: %dpx %dpx; margin: 0; }\n</style>\n",
		unpagedBaseCSS, unpagedWidthPx, heightPx+unpagedSlackPx)
	return insertBefore(html, "</head>", css, strings.Index)
}

// TooTallWarning returns what to tell the user when a page for content
// of heightPx is taller than the PDF format allows, or "" when it fits.
func TooTallWarning(heightPx int) string {
	pagePx := heightPx + unpagedSlackPx
	if pagePx <= maxPageHeightPx {
		return ""
	}
	const metersPerPx = 0.0254 / 96
	return fmt.Sprintf("the page is %.1f m long, but the PDF format allows only %.1f m (200 inches). "+
		"Some viewers, Adobe Reader among them, may show it blank; leave out -u to get normal pages",
		float64(pagePx)*metersPerPx, maxPageHeightPx*metersPerPx)
}

// ParseMeasuredHeight extracts the height recorded by measureScript
// from the DOM that Chromium's --dump-dom printed.
func ParseMeasuredHeight(dom string) (int, error) {
	m := measuredHeightRe.FindStringSubmatch(dom)
	if m == nil {
		return 0, fmt.Errorf("document height not found in rendered DOM (did the page finish loading?)")
	}
	return strconv.Atoi(m[1])
}

// insertBefore inserts insert before the occurrence of tag that find
// locates (strings.Index for the first, strings.LastIndex for the last).
func insertBefore(html, tag, insert string, find func(s, substr string) int) (string, error) {
	i := find(html, tag)
	if i < 0 {
		return "", fmt.Errorf("template output has no %s tag; cannot render unpaged", tag)
	}
	return html[:i] + insert + html[i:], nil
}
