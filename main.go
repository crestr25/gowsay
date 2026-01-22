package main

import (
	"bufio"
	"fmt"
	"strings"
	// "io"
	"os"
)

func main() {
	info, _ := os.Stdin.Stat()
	if info.Mode()&os.ModeCharDevice != 0 {
		fmt.Println("This Command works with pipes, pipe something......")
		fmt.Println("Usage: command | gowsay")
		return
	}

	// instantiate new bufio reader
	reader := bufio.NewReader(os.Stdin)
	var lines []string
	var inputStr string
	maxLen := 0

	for {
		input, _, err := reader.ReadLine()
		if err != nil {
			break
		}
		
		inputStr = string(input)
		
		if len(inputStr) > maxLen {
			maxLen = len(inputStr)
			fmt.Println(maxLen)
		}

		lines = append(lines, string(input))
	}

	cowString := buildBalloon(lines, maxLen)

	fmt.Println(cowString)
}

func buildBalloon(lines []string, maxwidth int) string {
	var output []string
	lineCount := len(lines)
	borders := []string{"/", "\\", "\\", "/", "|", "<", ">"}
	output = append(output, " " + strings.Repeat("_", maxwidth + 2))


	if lineCount == 1 {
		output = append(output, fmt.Sprintf("%s %s %s", borders[5], lines[0], borders[6]))
	} else {

	}

	output = append(output, " " + strings.Repeat("-", maxwidth + 2))

	return strings.Join(output, "\n")

}
