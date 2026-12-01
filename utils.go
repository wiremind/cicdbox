package main

import (
	"bufio"
	"fmt"
	"io"
)

const (
	MAX_LINE_SIZE         = 64 * 1024 * 1024
	COLLAPSED_SECTION_END = `\e[0Ksection_end:1664723888:section\r\e[0K`
)

func newLineScanner(r io.Reader) *bufio.Scanner {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), MAX_LINE_SIZE)
	return scanner
}

func panicOnError(e error) {
	if e != nil {
		panic(e)
	}
}

func collapsedSectionStart(header string) string {
	return fmt.Sprintf(`\e[0Ksection_start:1664723888:section[collapsed=true]\r\e[0K%s`, header)
}

func echoCollapsed(w io.Writer, header string, body []string) {
	echo(w, collapsedSectionStart(header))
	for _, line := range body {
		echo(w, line)
	}
	echo(w, COLLAPSED_SECTION_END)
}
