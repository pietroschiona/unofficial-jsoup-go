// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "testing"

// Contract: TagSet.initHtmlDefault registers Tag.Data for `<script>` in the SVG
// namespace too. Without the flag the serialiser builds a TextNode and escapes
// it on output: `=>` becomes `=&gt;` (defect 2, fuzz case 2374).
// Oracle: jsoup.jar, `<svg><script>a => b & c</script></svg>`.
func TestSvgScriptDataNonEscapato(t *testing.T) {
	got := ParseHTML([]byte("<svg><script>a => b & c</script></svg>"))
	want := `<html><head></head><body><svg><script>a => b & c</script></svg></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Control: the HTML branch stays Data without SVG too, otherwise the test
// above would pass for the wrong reason.
func TestHtmlScriptDataNonEscapato(t *testing.T) {
	got := ParseHTML([]byte("<script>a => b & c</script>"))
	want := `<html><head><script>a => b & c</script></head><body></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Contract: ProcessingInstruction.outerHtmlHead writes the space after the
// target in HTML syntax even when the data is empty; in XML it writes it only
// when the data is not empty (defect 3, fuzz case 399497256).
// Oracle: jsoup.jar, `<p>x</p><?caption ?>` and `<p>x</p><?pi data?><?empty ?>`.
func TestProcessingInstructionSpazioInHtml(t *testing.T) {
	got := ParseHTML([]byte("<p>x</p><?caption ?>"))
	want := `<html><head></head><body><p>x</p><?caption ?></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}

	got = ParseHTML([]byte("<p>x</p><?pi data?><?empty ?>"))
	want = `<html><head></head><body><p>x</p><?pi data?><?empty ?></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Controllo: in XML lo spazio sparisce se la data e' vuota.
func TestProcessingInstructionSpazioInXml(t *testing.T) {
	got := ParseXML([]byte("<r><?empty ?></r>"))
	want := "<r><?empty?></r>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}
