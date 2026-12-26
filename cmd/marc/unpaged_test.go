package main

import (
	"strings"
	"testing"
)

const sampleHTML = "<html><head><title>t</title></head><body><main>x</main></body></html>"

func TestUnpagedHTMLInjectsPageSizeWithSlack(t *testing.T) {
	got, err := UnpagedHTML(sampleHTML, 1000)
	if err != nil {
		t.Fatal(err)
	}
	want := "@page { size: 900px 1004px; margin: 0; }"
	if !strings.Contains(got, want) {
		t.Errorf("missing %q in:\n%s", want, got)
	}
	if strings.Index(got, "@page") > strings.Index(got, "</head>") {
		t.Error("style must be injected inside <head>")
	}
}

func TestUnpagedHTMLRequiresHead(t *testing.T) {
	if _, err := UnpagedHTML("<body></body>", 100); err == nil {
		t.Error("expected error for HTML without </head>")
	}
}

func TestMeasurementHTMLInjectsStyleAndScript(t *testing.T) {
	got, err := MeasurementHTML(sampleHTML)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "data-marc-height") {
		t.Error("missing measuring script")
	}
	if strings.Index(got, "<script>") < strings.Index(got, "</main>") {
		t.Error("script must come after the body content")
	}
	if strings.Contains(got, "@page") {
		t.Error("measurement pass must not set a page size")
	}
}

func TestMeasurementHTMLSkipsBodyTagInsideScript(t *testing.T) {
	// Embedded scripts (e.g. Mermaid) can contain the literal string
	// "</body>"; the measuring script must go before the real one.
	html := `<html><head></head><body><main>x</main><script>var s = "</body>";</script></body></html>`
	got, err := MeasurementHTML(html)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `var s = "</body>";</script>`) {
		t.Errorf("embedded script was split:\n%s", got)
	}
	if strings.Index(got, "data-marc-height") < strings.Index(got, `var s = "</body>";`) {
		t.Error("measuring script must come after the embedded script")
	}
}

func TestParseMeasuredHeight(t *testing.T) {
	h, err := ParseMeasuredHeight(`<html><body data-marc-height="2345"><main></main></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	if h != 2345 {
		t.Errorf("got %d, want 2345", h)
	}
}

func TestParseMeasuredHeightMissing(t *testing.T) {
	if _, err := ParseMeasuredHeight("<html><body></body></html>"); err == nil {
		t.Error("expected error when height attribute is absent")
	}
}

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

func TestUseScreenDesign(t *testing.T) {
	for name, c := range map[string]struct{ input, want string }{
		"print":       {"<style>@media print { a }</style>", "<style>@media speech { a }</style>"},
		"screen":      {"<style>@media screen{ a }</style>", "<style>@media all{ a }</style>"},
		"both":        {"<style>@media screen, print { a }</style>", "<style>@media all, speech { a }</style>"},
		"width":       {"<style>@media (max-width: 600px) { a }</style>", "<style>@media (max-width: 600px) { a }</style>"},
		"in the text": {"<p>@media print { a }</p>", "<p>@media print { a }</p>"},
	} {
		if got := useScreenDesign(c.input); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}
