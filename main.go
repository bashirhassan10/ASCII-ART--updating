package main

import(
	"fmt"
	"os"
	"strings"
)
func main() {
	if len(os.Args) > 4 {
		fmt.Println("usage: go run . \"text\"")
		return
	}
	lines := loadBanner()
	text := os.Args[1]

	text = strings.ReplaceAll(text, "\n", "\\n")
	parts := strings.Split(text, "\\n")

	for i, parts := range parts {
		if parts == "" {
			fmt.Println()
		} else {
			renderASCII(parts, lines)
		}
		if i < len(parts)-1 {
			fmt.Println()
		}
	}
}