// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

// Seam: the first line of the input is the safelist profile
// (`basic` | `simpleText` | `relaxed`), the remaining lines are the HTML to
// clean. Writes jsoup.clean(html, Safelist.<profilo>) as UTF-8 to stdout with no
// extra bytes. Unknown profile or empty input: message on stderr, exit 2.
// Mirrors modules/jsoup/source/driver/Clean.java.

import (
	"io"
	"os"
	"strings"

	"github.com/pietroschiona/unofficial-jsoup-go/port/jsoup"
)

func main() {
	path := inputPath(os.Args[1:])

	var raw []byte
	var err error
	if path == "" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(2)
	}

	input := string(raw)
	newline := strings.IndexByte(input, '\n')
	profile := input
	html := ""
	if newline >= 0 {
		profile = input[:newline]
		html = input[newline+1:]
	}
	profile = strings.TrimSuffix(profile, "\r")

	safelist := safelistFor(profile)
	if len(raw) == 0 || safelist == nil {
		os.Stderr.WriteString("profilo sconosciuto o input vuoto: " + profile)
		os.Exit(2)
	}

	out := jsoup.CleanHTML([]byte(html), safelist)
	os.Stdout.WriteString(out)
}

func safelistFor(profile string) *jsoup.Safelist {
	switch profile {
	case "basic":
		return jsoup.SafelistBasic()
	case "simpleText":
		return jsoup.SafelistSimpleText()
	case "relaxed":
		return jsoup.SafelistRelaxed()
	default:
		return nil
	}
}

func inputPath(args []string) string {
	path := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--service" {
			i++
			continue
		}
		path = args[i]
	}
	return path
}
