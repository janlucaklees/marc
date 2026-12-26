package main

import "testing"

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
