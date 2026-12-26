package main

import (
	"regexp"
	"strings"
)

var fenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")

// PreprocessNewpage turns every line that holds only `\newpage` into
// pandoc's `::: pagebreak :::` fenced div, which the template's CSS turns
// into a page break. The empty lines around it let the marker stand directly
// below a paragraph. Lines in code blocks stay as they are.
func PreprocessNewpage(src string) string {
	lines := strings.Split(src, "\n")
	fence := "" // what opened the code block we are in
	for i, line := range lines {
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case strings.HasPrefix(m[1], fence) && strings.TrimSpace(line) == m[1]:
				fence = ""
			}
			continue
		}
		if fence == "" && !strings.HasPrefix(line, "    ") && strings.TrimSpace(line) == `\newpage` {
			lines[i] = "\n::: pagebreak\n:::\n"
		}
	}
	return strings.Join(lines, "\n")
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
