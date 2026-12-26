package main

import (
	"strings"
	"testing"
)

func TestTooTallWarning(t *testing.T) {
	// 14,400 points is the tallest page of the PDF format: 19,200 px.
	if got := TooTallWarning(19200 - unpagedSlackPx); got != "" {
		t.Errorf("a page of exactly the allowed height was warned about: %q", got)
	}
	got := TooTallWarning(28800 - unpagedSlackPx)
	if !strings.Contains(got, "7.6 m") || !strings.Contains(got, "5.1 m") {
		t.Errorf("warning does not name the height and the limit: %q", got)
	}
}
