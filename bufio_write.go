package main

import (
	"bufio"
	"os"
)

func main() {
	writer := bufio.NewWriter(os.Stdout)
	_, _ = writer.WriteString("Assalamualaikum\n")
	_, _ = writer.WriteString("Hamdan Syakuron\n")
	writer.Flush()
}