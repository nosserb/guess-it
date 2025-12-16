package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

func processInput(input io.Reader, output io.Writer) {
	cfg := DefaultConfig()
	scanner := bufio.NewScanner(input)
	history := []int{}

	for scanner.Scan() {
		line := scanner.Text()

		if line == "exit" {
			return
		}

		value, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintln(output, "0 0")
			continue
		}

		history = append(history, value)

		min, max := Predict(history, cfg)
		fmt.Fprintf(output, "%d %d\n", min, max)
	}
}

func main() {
	processInput(os.Stdin, os.Stdout)
}
