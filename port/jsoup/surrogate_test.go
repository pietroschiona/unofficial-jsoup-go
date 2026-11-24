// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "testing"

// Contract: lone surrogates.
//
// Java has 16-bit Strings and `Character.toChars(0xDCAD)` returns the lone
// char 0xDCAD: the codepoint stays in the text and `Entities.escape` treats it
// as not encodable in UTF-8, so it emits it as a numeric reference
// (`&#xdcad;`). Source: `&#xDCAD` in the corpus (with or without `;`).
//
// Go has no runes for 0xD800-0xDFFF: `string(rune(0xDCAD))` and
// `strings.Builder.WriteRune(0xDCAD)` silently write U+FFFD, and that is the
// defect measured by the divergence test (defect 1).
//
// Chosen representation: **WTF-8**, that is UTF-8 extended to surrogates
// (`ED A0 80`..`ED BF BF`, 3 bytes). Reasons:
//   - a surrogate has no other encoding in a Go string, which is a byte
//     sequence;
//   - its byte width is that of the Java code unit, so copying, slicing and
//     comparisons stay one-to-one;
//   - the serialiser recognises it and reproduces `&#x<hex>;` as Java does;
//   - on *input* the same sequence stays rejected: `decodeUTF8` mimics the
//     JDK decoder and substitutes U+FFFD (see the control test).
//
// Consequence to remember: a Go `for range` over text containing a lone
// surrogate yields three RuneErrors. Anyone iterating the text to transform it
// must use `nextCodepoint`/`writeCodepoint`.

func TestLoneSurrogateReferenceInText(t *testing.T) {
	// Output dell'oracle Java (jsoup.jar, commit d90d575) sullo stesso input.
	got := ParseHTML([]byte(`<p>x&#xDCAD;y</p>`))
	want := `<html><head></head><body><p>x&#xdcad;y</p></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestLoneSurrogateReferenceWithoutSemicolon(t *testing.T) {
	// Forma che il corpus jsoup-upstream usa (fuzz-1580, fuzz-1607, fuzz-1611).
	got := ParseHTML([]byte(`<p>&#xDCAD&#xDACD</p>`))
	want := `<html><head></head><body><p>&#xdcad;&#xdacd;</p></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestLoneSurrogateReferenceInAttribute(t *testing.T) {
	got := ParseHTML([]byte(`<p title="&#xDCAD;">a</p>`))
	want := `<html><head></head><body><p title="&#xdcad;">a</p></body></html>`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestInvalidUTF8InputStillReplaced(t *testing.T) {
	// Controllo: la sequenza WTF-8 in *ingresso* non e' un surrogato, e' input
	// malformato. Il JDK la decodifica come un solo U+FFFD; il port deve fare
	// lo stesso, altrimenti la rappresentazione interna sarebbe un'ambiguita'.
	got := ParseHTML([]byte("<p>\xed\xb2\xad</p>"))
	want := "<html><head></head><body><p>�</p></body></html>"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}
