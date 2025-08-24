package repl

import (
	"strings"
	"bufio"
)

func StartREPL() {
	for {

	}
}

func CleanInput(text string) []string {
	strs := strings.Trim(text, " ")
	strsAux := strings.Split(strs, " ")
	return strsAux
}
