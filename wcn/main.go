package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		fmt.Println(normalizeWC(os.Args[1]))
		return
	}

	fi, err := os.Stdin.Stat()
	if err != nil {
		panic(err)
	}
	if (fi.Mode() & os.ModeCharDevice) != 0 {
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if wc := normalizeWC(line); wc != "" {
			fmt.Println(wc)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
