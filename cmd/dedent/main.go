package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"dedent"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var sb strings.Builder
	for sc.Scan() {
		sb.WriteString(sc.Text())
		sb.WriteString("\n")
	}
	fmt.Print(dedent.Dedent(sb.String()))
}
