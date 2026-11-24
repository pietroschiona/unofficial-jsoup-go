// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

import "testing"

// Contratto: surrogati isolati.
//
// Java ha String a 16 bit e `Character.toChars(0xDCAD)` restituisce il char
// solitario 0xDCAD: il codepoint resta nel testo e `Entities.escape` lo vede
// come non codificabile in UTF-8, quindi lo emette come reference numerica
// (`&#xdcad;`). Fonte: `&#xDCAD` nei corpus (con o senza `;`).
//
// Go non ha rune per 0xD800-0xDFFF: `string(rune(0xDCAD))` e
// `strings.Builder.WriteRune(0xDCAD)` scrivono in silenzio U+FFFD, ed e' il
// difetto misurato dal test di divergenza (difetto 1).
//
// Rappresentazione scelta: **WTF-8**, cioe' UTF-8 esteso ai surrogati
// (`ED A0 80`..`ED BF BF`, 3 byte). Motivi:
//   - un surrogato non ha altra codifica in una stringa Go, che e' una
//     sequenza di byte;
//   - la larghezza in byte e' quella del code unit Java, quindi copia,
//     slicing e confronti restano uno-a-uno;
//   - il serializzatore la riconosce e riproduce `&#x<hex>;` come Java;
//   - in *ingresso* la stessa sequenza resta rifiutata: `decodeUTF8` mima il
//     decoder JDK e la sostituisce con U+FFFD (vedi il test di controllo).
//
// Conseguenza da ricordare: un `for range` Go su testo contenente un
// surrogato isolato produce tre RuneError. Chi itera il testo per trasformarlo
// deve usare `nextCodepoint`/`writeCodepoint`.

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
