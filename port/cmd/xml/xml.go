// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

import (
	"io"
	"os"

	"github.com/pietroschiona/unofficial-jsoup-go/port/jsoup"
)

// Seam: un documento XML su stdin, oppure su argv (ultimo argomento non-option)
// quando il runner lo passa come file. Parsa con l'equivalente di
// Parser.xmlParser() e scrive doc.outerHtml() in UTF-8, nessun byte aggiunto.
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
		os.Exit(1)
	}
	os.Stdout.WriteString(jsoup.ParseXML(raw))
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
