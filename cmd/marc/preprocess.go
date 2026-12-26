package main

import (
	"regexp"
	"strings"
)

// pageBreakMarker stands for `\newpage` while pandoc reads the text. The
// command itself won't do: pandoc takes it for TeX and swallows what follows,
// a link on the next line for example, as its argument.
const pageBreakMarker = "marcPageBreakMarker"

var newpageRe = regexp.MustCompile(`(?m)^([ \t>]*)\\newpage(?:\{\})?[ \t]*(\r?)$`)

// MarkNewpages puts the marker in place of every line with nothing but
// `\newpage`. The filter pagebreak.lua takes it from there; it knows which of
// them are code.
func MarkNewpages(src string) string {
	return newpageRe.ReplaceAllString(src, "${1}"+pageBreakMarker+"${2}")
}

// ExtractTitle returns the text of the first top-level Markdown
// heading (a line beginning with "# ") in src, or "" if none is
// found. Mirrors render.sh's `grep '^# ' | head -1` step, used to set
// the rendered document's <title>.
func ExtractTitle(src string) string {
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}
