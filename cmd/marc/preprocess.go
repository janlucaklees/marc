package main

import "strings"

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
