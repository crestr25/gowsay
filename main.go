package main

import (
	"bufio"
	"fmt"
	"strings"
	// "io"
	"os"
	"unicode/utf8"
	"flag"
)

func main() {
	
	// Flag parse
	wordPtr := flag.String("f", "cow", "Figure name. Values are cow, sheep and tux!")
	flag.Parse()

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

	for {
		input, _, err := reader.ReadLine()
		if err != nil {
			break
		}

		inputStr = string(input)

		lines = append(lines, inputStr)
	}
	lines = tabsToSpaces(lines)
	maxLen := calcMaxWidth(lines)
	lines = normalizeString(lines, maxLen)

	cowString := buildBalloon(lines, maxLen)

	fmt.Println(cowString)
	printFigure(*wordPtr)
}


func printFigure(figure string) {
	var cow = `         \  ^__^
          \ (oo)\_______
	    (__)\       )\/\
	        ||----w |
	        ||     ||
		`

	var sheep = `         \   __
          \ UooU\.'@@@@@@'.
            \__/(@@@@@@@@@@)
                 (@@@@@@@@)
                 'vv~~~~vv'
	 `
	var tux = `         \    .--.
          \  |o_o |
             |:_/ |
            //   \ \
           (|     | )
           /'\_   _/ \
           \___)=(___/
		`
	
	figureClean := strings.ToLower(figure)

	switch figureClean {
		case "cow":
			fmt.Println(cow)
		case "sheep":
			fmt.Println(sheep)
		case "tux":
			fmt.Println(tux)
		case "default":
			fmt.Println(cow)
	}
}

func normalizeString(lines []string, maxwidth int) []string {
	res := []string{}

	for _, line := range lines {
		normLine := line + strings.Repeat(" ", maxwidth-len(line))
		res = append(res, normLine)
	}

	return res
}

func tabsToSpaces(lines []string) []string {
	var ret []string
	for _, l := range lines {
		l = strings.ReplaceAll(l, "\t", "    ")
		ret = append(ret, l)
	}
	return ret
}

func calcMaxWidth(lines []string) int {
	maxLen := 0
	for _, line := range lines {

		lineLen := utf8.RuneCountInString(line)
		if lineLen > maxLen {
			maxLen = lineLen
		}
	}

	return maxLen
}

func buildBalloon(lines []string, maxwidth int) string {
	var output []string
	lineCount := len(lines)
	borders := []string{"/", "\\", "|", "<", ">"}
	output = append(output, " "+strings.Repeat("_", maxwidth+2))

	if lineCount == 1 {
		output = append(output, fmt.Sprintf("%s %s %s", borders[3], lines[0], borders[4]))
	} else {
		output = append(output, fmt.Sprintf("%s %s %s", borders[0], lines[0], borders[1]))
		for i := 1; i < lineCount-1; i++ {
			output = append(output, fmt.Sprintf("%s %s %s", borders[2], lines[i], borders[2]))
		}
		output = append(output, fmt.Sprintf("%s %s %s", borders[1], lines[len(lines)-1], borders[0]))
	}

	output = append(output, " "+strings.Repeat("-", maxwidth+2))

	return strings.Join(output, "\n")

}
