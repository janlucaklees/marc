package main

import "testing"

func TestPreprocessNewpage(t *testing.T) {
	const pageBreak = "\n::: pagebreak\n:::\n"
	for name, c := range map[string]struct{ input, want string }{
		"on its own":          {"a\n\n\\newpage\n\nb\n", "a\n\n" + pageBreak + "\n\nb\n"},
		"directly below text": {"a\n\\newpage\nb\n", "a\n" + pageBreak + "\nb\n"},
		"twice":               {"\\newpage\n\\newpage", pageBreak + "\n" + pageBreak},
		"in a sentence":       {"Write `\\newpage` for a break.", "Write `\\newpage` for a break."},
		"in a code block":     {"```tex\n\\newpage\n```\n\\newpage", "```tex\n\\newpage\n```\n" + pageBreak},
		"in a longer fence":   {"~~~~\n~~~\n\\newpage\n~~~~", "~~~~\n~~~\n\\newpage\n~~~~"},
		"in indented code":    {"    \\newpage", "    \\newpage"},
		"Windows line ends":   {"a\r\n\\newpage\r\nb", "a\r\n" + pageBreak + "\nb"},
	} {
		if got := PreprocessNewpage(c.input); got != c.want {
			t.Errorf("%s: PreprocessNewpage() = %q, want %q", name, got, c.want)
		}
	}
}

func TestExtractTitle_findsFirstHeading(t *testing.T) {
	src := "intro text\n# Systemdokumentation Renaissance\n\nmore text\n# Second Heading\n"
	got := ExtractTitle(src)
	want := "Systemdokumentation Renaissance"
	if got != want {
		t.Errorf("ExtractTitle() = %q, want %q", got, want)
	}
}

func TestExtractTitle_noHeadingReturnsEmpty(t *testing.T) {
	src := "no headings here\njust text\n"
	got := ExtractTitle(src)
	if got != "" {
		t.Errorf("ExtractTitle() = %q, want empty string", got)
	}
}

func TestExtractTitle_ignoresSubheadings(t *testing.T) {
	src := "## Not a title\n# Actual Title\n"
	got := ExtractTitle(src)
	want := "Actual Title"
	if got != want {
		t.Errorf("ExtractTitle() = %q, want %q", got, want)
	}
}
