package main

import (
	"fmt"
	"strings"
)

type command struct {
	COM   string
	VALUE any
}

var dt []command

func debug() {
	for i := 0; i < len(dt); i++ {
		fmt.Println(i, " ", dt[i].COM, " ", dt[i].VALUE)
	}
}

func parseline(line string) {
	words := strings.Fields(line)
	for i := 0; i < len(words); i++ {
		switch words[i] {
		case "push":
			dt = append(dt, command{COM: "PUSH", VALUE: words[i+1]})
		case "print":
			dt = append(dt, command{COM: "PRINT", VALUE: words[i+1]})
		default:
			continue
		}
	}
}

func Lexer_78E(text string) []command {
	line := strings.Split(text, "\n")
	for _, ln := range line {
		parseline(ln)
	}
	return dt
}
