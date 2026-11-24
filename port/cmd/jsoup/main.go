// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

import (
	"os"

	"github.com/pietroschiona/unofficial-jsoup-go/port/jsoup"
)

func main() {
	if len(os.Args) != 2 {
		os.Stderr.WriteString("usage: jsoup <input.html>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(2)
	}
	os.Stdout.WriteString(jsoup.ParseHTML(raw))
}
