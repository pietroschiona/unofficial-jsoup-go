// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "testing"

// Contratto: TagSet.initHtmlDefault registra Tag.Data anche per `<script>` nel
// namespace SVG. Senza il flag il serializzatore costruisce un TextNode e lo
// escapa in uscita: `=>` diventa `=&gt;` (difetto 2, caso fuzz-2374).
// Oracle: jsoup.jar, `<svg><script>a => b & c</script></svg>`.
func TestSvgScriptDataNonEscapato(t *testing.T) {
	got := ParseHTML([]byte("<svg><script>a => b & c</script></svg>"))
	want := `<html><head></head><body><svg><script>a => b & c</script></svg></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Controllo: il ramo HTML resta Data anche senza SVG, altrimenti il test sopra
// passerebbe per il motivo sbagliato.
func TestHtmlScriptDataNonEscapato(t *testing.T) {
	got := ParseHTML([]byte("<script>a => b & c</script>"))
	want := `<html><head><script>a => b & c</script></head><body></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// Contratto: ProcessingInstruction.outerHtmlHead scrive lo spazio dopo il
// target sempre in sintassi HTML, anche quando la data e' vuota; in XML lo
// scrive solo se la data non e' vuota (difetto 3, caso fuzz-399497256).
// Oracle: jsoup.jar, `<p>x</p><?caption ?>` e `<p>x</p><?pi data?><?empty ?>`.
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
