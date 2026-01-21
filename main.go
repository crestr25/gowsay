package main

import (
	// "bufio"
	"fmt"
	// "io"
	"os"
)

func main() {
	info, _ := os.Stdin.Stat()
	// reader := bufio.NewReader(os.Stdin)
	if info.Mode()&os.ModeCharDevice != 0 {
		fmt.Println("holi")
	}
}
