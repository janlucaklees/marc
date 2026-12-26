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

	// unpagedBaseCSS is the little that both passes need on top of the
	// template. It never touches the look, which is the template's job.
	//
	// Long lines of code wrap, because a PDF can't scroll sideways. A body
	// as tall as the window would be as tall as the whole page when printed
	// and, with its margins, spill onto a second one. And with a page break,
	// \newpage included, the PDF would get a second page as tall as the
	// document.
	unpagedBaseCSS = `html { width: 900px; }
html, body { height: auto !important; min-height: 0 !important; }
pre > code.sourceCode { white-space: pre-wrap; }
pre > code.sourceCode > span { display: inline-block; text-indent: -5em; padding-left: 5em; }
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

var (
	measuredHeightRe = regexp.MustCompile(`data-marc-height="(\d+)"`)
	styleElementRe   = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	mediaRuleRe      = regexp.MustCompile(`(?i)@media[^{;]*`)
	printRe          = regexp.MustCompile(`(?i)\bprint\b`)
	screenRe         = regexp.MustCompile(`(?i)\bscreen\b`)
)

// useScreenDesign makes the print pass follow the template's rules for the
// screen, since a PDF without pages is read there. Chromium has no option for
// that, so the rules themselves change: those for the screen apply always,
// those for print to "speech", which never applies here.
func useScreenDesign(html string) string {
	return styleElementRe.ReplaceAllStringFunc(html, func(style string) string {
		return mediaRuleRe.ReplaceAllStringFunc(style, func(rule string) string {
			return screenRe.ReplaceAllString(printRe.ReplaceAllString(rule, "speech"), "all")
		})
	})
}

// MeasurementHTML returns html prepared for the measuring pass: the
// unpaged base CSS plus the script that records the document height.
func MeasurementHTML(html string) (string, error) {
	withCSS, err := insertBefore(useScreenDesign(html), "</head>", "<style>\n"+unpagedBaseCSS+"\n</style>\n", strings.Index)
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
	return insertBefore(useScreenDesign(html), "</head>", css, strings.Index)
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
