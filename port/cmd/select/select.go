// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

import (
	"io"
	"os"
	"strings"

	"github.com/pietroschiona/unofficial-jsoup-go/port/jsoup"
)

// Seam: first line of the file = CSS selector, following lines = HTML.
// For every selected element it writes outerHtml() + "\n"; no match = no bytes.
// Invalid selector: SelectorParseException message on stderr, exit 2.
// It accepts the file on argv (last non-option argument) or, without a file, on stdin.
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
	selector, html := input, ""
	if newline >= 0 {
		selector = input[:newline]
		html = input[newline+1:]
	}
	selector = strings.TrimSuffix(selector, "\r")

	doc := jsoup.ParseDocument([]byte(html))
	out, selErr := jsoup.Select(selector, doc)
	if selErr != nil {
		os.Stderr.WriteString(selErr.Error())
		os.Exit(2)
	}
	os.Stdout.WriteString(out)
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
